package mark

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	scrambleRounds  = 10
	scrambleContext = "github.com/luminyra/mark scrambler v1\x00"
	minScrambleKey  = 16
	minScrambleBits = 16
)

// Scrambler turns int64 IDs, such as sequential primary keys, into public
// texts that show neither how many IDs there are nor which came first, and
// back. Under one key each ID has exactly one text, of a fixed length, and
// different IDs have different texts, so nothing has to be stored.
//
// This is obfuscation. It is not encryption: the same ID always gives the same
// text, and the text is not authenticated. It is not authorization: every
// well-formed text decodes to some ID, whether or not that ID exists, so check
// that the caller may see what the ID names.
//
// A Scrambler comes from [NewScrambler] and is safe for concurrent use.
type Scrambler struct {
	block cipher.Block
	bits  int
}

// NewScrambler returns a Scrambler for IDs of the given number of bits: an
// even number from 16 to 64.
//
// With 64 bits it takes every int64, and texts have 13 characters. With fewer
// it takes IDs from 0 up to but not including 2 to the power of bits, and texts
// have one character for every 5 bits, rounded up: 8 for 40 bits, 10 for 50.
// The more of the domain is in use, the more guessed texts name an existing
// ID, so prefer 64 unless texts must be short.
//
// The key must have at least 16 bytes and should be random and secret; whoever
// has it can decode and order the IDs. The purpose, such as a table name,
// separates uses of one key: the same ID has unrelated texts under different
// purposes. Key, purpose and bits all determine the texts, so changing any of
// them invalidates every text already given out.
func NewScrambler(key []byte, purpose string, bits int) (*Scrambler, error) {
	if len(key) < minScrambleKey {
		return nil, errors.New("mark: a scrambler key must have at least 16 bytes")
	}
	if bits < minScrambleBits || bits > 64 || bits%2 != 0 {
		return nil, fmt.Errorf("mark: a scrambler takes an even number of bits from 16 to 64, not %d", bits)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(scrambleContext))
	mac.Write([]byte{byte(bits)})
	mac.Write([]byte(purpose))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		return nil, fmt.Errorf("mark: creating the scrambler cipher: %w", err)
	}
	return &Scrambler{block: block, bits: bits}, nil
}

// Encode returns the text of id: digits and lowercase letters without i, l, o
// and u. It fails with [ErrRange] if id is outside the domain.
func (s *Scrambler) Encode(id int64) (string, error) {
	x := uint64(id)
	if x>>s.bits != 0 {
		return "", fmt.Errorf("%w: the scrambler takes IDs of %d bits", ErrRange, s.bits)
	}
	x = s.permute(x)
	var buf [13]byte
	text := buf[:s.textLen()]
	for i := len(text) - 1; i >= 0; i-- {
		text[i] = lower32[x&31]
		x >>= 5
	}
	return string(text), nil
}

// Decode returns the ID with the given text. It accepts exactly the texts that
// [Scrambler.Encode] can return, one for each ID of the domain, and fails with
// [ErrSyntax] for all others. A text made with another key, purpose or number
// of bits is not detected as long as its length fits: it decodes to an
// unrelated ID.
func (s *Scrambler) Decode(text string) (int64, error) {
	if len(text) != s.textLen() {
		return 0, fmt.Errorf("%w: a scrambled ID of %d bits has %d characters", ErrSyntax, s.bits, s.textLen())
	}
	var x uint64
	for i := range len(text) {
		d := strict32[text[i]]
		if d == noDigit {
			return 0, fmt.Errorf("%w: a scrambled ID has only digits and lowercase letters without i, l, o and u", ErrSyntax)
		}
		// The first character carries the bits left over by the others.
		if i == 0 && d>>(s.bits-5*(len(text)-1)) != 0 {
			return 0, fmt.Errorf("%w: the scrambled ID does not fit in %d bits", ErrSyntax, s.bits)
		}
		x = x<<5 | uint64(d)
	}
	return int64(s.invert(x)), nil
}

// textLen returns the number of characters that hold the bits, 5 in each.
func (s *Scrambler) textLen() int { return (s.bits + 4) / 5 }

// permute maps the domain onto itself with a balanced Feistel network: each
// round swaps the halves and XORs one with a function of the other, which
// invert can undo whatever the function is.
func (s *Scrambler) permute(x uint64) uint64 {
	var buf [aes.BlockSize]byte
	half := s.bits / 2
	l, r := uint32(x>>half), uint32(x&(1<<half-1))
	for i := range scrambleRounds {
		l, r = r, l^s.round(&buf, i, r)
	}
	return uint64(l)<<half | uint64(r)
}

func (s *Scrambler) invert(x uint64) uint64 {
	var buf [aes.BlockSize]byte
	half := s.bits / 2
	l, r := uint32(x>>half), uint32(x&(1<<half-1))
	for i := scrambleRounds - 1; i >= 0; i-- {
		l, r = r^s.round(&buf, i, l), l
	}
	return uint64(l)<<half | uint64(r)
}

// round returns half a domain's bits of AES over the round number and v.
func (s *Scrambler) round(buf *[aes.BlockSize]byte, i int, v uint32) uint32 {
	*buf = [aes.BlockSize]byte{0: byte(i)}
	binary.BigEndian.PutUint32(buf[4:], v)
	s.block.Encrypt(buf[:], buf[:])
	return binary.BigEndian.Uint32(buf[:]) >> (32 - s.bits/2)
}
