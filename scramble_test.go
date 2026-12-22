package mark

import (
	"bytes"
	"crypto/aes"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"math"
	"math/big"
	"math/bits"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"
)

var testKey = []byte("0123456789abcdef0123456789abcdef")

func mustScrambler(t testing.TB, key []byte, purpose string, bits int) *Scrambler {
	t.Helper()
	s, err := NewScrambler(key, purpose, bits)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestScramblerBijection encodes every ID of the small domains and checks that
// each text is new and decodes to its ID.
func TestScramblerBijection(t *testing.T) {
	for _, bits := range []int{16, 18, 20} {
		s := mustScrambler(t, testKey, "orders", bits)
		seen := make([]bool, 1<<bits)
		fixed := 0
		for id := range int64(1) << bits {
			x := s.permute(uint64(id))
			if x>>bits != 0 || seen[x] {
				t.Fatalf("%d bits: %d maps to %d, out of the domain or taken", bits, id, x)
			}
			seen[x] = true
			if x == uint64(id) {
				fixed++
			}
			text, err := s.Encode(id)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := s.Decode(text); got != id || err != nil {
				t.Fatalf("%d bits: Decode(%q) = %d, %v, want %d", bits, text, got, err, id)
			}
		}
		if fixed > 20 { // one is expected of a random permutation
			t.Errorf("%d bits: %d IDs map to themselves", bits, fixed)
		}
	}
}

// TestScramblerTexts checks for the smallest domain that Decode accepts exactly
// the 65,536 texts that exist among all of its length.
func TestScramblerTexts(t *testing.T) {
	s := mustScrambler(t, testKey, "", 16)
	accepted := 0
	text := make([]byte, 4)
	for n := range 1 << 20 {
		for i := range text {
			text[i] = lower32[n>>(15-5*i)&31]
		}
		id, err := s.Decode(string(text))
		if err != nil {
			if !errors.Is(err, ErrSyntax) {
				t.Fatal(err)
			}
			continue
		}
		accepted++
		if back, err := s.Encode(id); back != string(text) || err != nil {
			t.Fatalf("%q came back as %q, %v", text, back, err)
		}
	}
	if accepted != 1<<16 {
		t.Errorf("accepted %d texts", accepted)
	}
}

func TestScramblerRoundTrip(t *testing.T) {
	for bits := 16; bits <= 64; bits += 2 {
		s := mustScrambler(t, testKey, "orders", bits)
		mask := uint64(math.MaxUint64) >> (64 - bits)
		ids := []uint64{0, 1, mask, mask - 1, mask >> 1, mask>>1 + 1}
		for range 500 {
			ids = append(ids, rand.Uint64()&mask)
		}
		for _, id := range ids {
			text, err := s.Encode(int64(id))
			if err != nil || len(text) != (bits+4)/5 {
				t.Fatalf("%d bits: Encode(%d) = %q, %v", bits, id, text, err)
			}
			if got, err := s.Decode(text); got != int64(id) || err != nil {
				t.Fatalf("%d bits: Decode(%q) = %d, %v, want %d", bits, text, got, err, id)
			}
		}
	}
}

// referenceScramble follows the description in the README with big integers.
func referenceScramble(key []byte, purpose string, bits int, id uint64) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(append([]byte("github.com/luminyra/mark scrambler v1\x00"+string([]byte{byte(bits)})), purpose...))
	block, err := aes.NewCipher(mac.Sum(nil))
	if err != nil {
		panic(err)
	}
	half := uint(bits / 2)
	size := new(big.Int).Lsh(big.NewInt(1), half)
	left, right := new(big.Int).DivMod(new(big.Int).SetUint64(id), size, new(big.Int))
	for i := range 10 {
		in := make([]byte, 16)
		in[0] = byte(i)
		right.FillBytes(in[4:8])
		out := make([]byte, 16)
		block.Encrypt(out, in)
		f := new(big.Int).Rsh(new(big.Int).SetBytes(out), 128-half)
		left, right = right, f.Xor(f, left)
	}
	n := new(big.Int).Add(left.Mul(left, size), right)
	text := n.Text(32) // 0-9a-v
	text = strings.Repeat("0", (bits+4)/5-len(text)) + text
	return strings.Map(func(r rune) rune {
		return rune(lower32[strings.IndexRune("0123456789abcdefghijklmnopqrstuv", r)])
	}, text)
}

func TestScramblerReference(t *testing.T) {
	for bits := 16; bits <= 64; bits += 2 {
		s := mustScrambler(t, testKey, "orders", bits)
		for range 200 {
			id := rand.Uint64() >> (64 - bits)
			got, err := s.Encode(int64(id))
			if want := referenceScramble(testKey, "orders", bits, id); got != want || err != nil {
				t.Fatalf("%d bits: Encode(%d) = %q, %v, want %q", bits, id, got, err, want)
			}
		}
	}
}

// TestScramblerGolden pins the texts. They are in links and other systems, so a
// change here breaks every user.
func TestScramblerGolden(t *testing.T) {
	for _, test := range []struct {
		purpose string
		bits    int
		id      int64
		want    string
	}{
		{"orders", 64, 1, "f98a0yy8qaf9q"},
		{"orders", 64, 2, "exwc6a9eby596"},
		{"orders", 64, -1, "5n3q3v2w2ttqj"},
		{"orders", 64, math.MaxInt64, "czs6t302fvcd7"},
		{"users", 64, 1, "2drqgfysbc0ay"},
		{"orders", 40, 1, "6e3kkzx8"},
		{"orders", 40, 1<<40 - 1, "0fq21c45"},
		{"", 16, 0, "1fvq"},
	} {
		s := mustScrambler(t, testKey, test.purpose, test.bits)
		if got, err := s.Encode(test.id); got != test.want || err != nil {
			t.Errorf("%q, %d bits: Encode(%d) = %q, %v, want %q", test.purpose, test.bits, test.id, got, err, test.want)
		}
	}
}

// TestScramblerHidesOrder checks on consecutive IDs that a text says nothing
// about the order, that one step changes half the bits, and that keys,
// purposes and sizes are unrelated.
func TestScramblerHidesOrder(t *testing.T) {
	const n = 20_000
	for _, size := range []int{20, 40, 64} {
		s := mustScrambler(t, testKey, "orders", size)
		up, flipped := 0, 0
		for id := range uint64(n) {
			a, b := s.permute(id), s.permute(id+1)
			if a < b {
				up++
			}
			flipped += bits.OnesCount64(a ^ b)
		}
		if up < n*47/100 || up > n*53/100 {
			t.Errorf("%d bits: %d of %d steps go up", size, up, n)
		}
		if mean := float64(flipped) / n / float64(size); mean < 0.48 || mean > 0.52 {
			t.Errorf("%d bits: a step changes %.3f of the bits", size, mean)
		}
	}
	base, _ := mustScrambler(t, testKey, "orders", 64).Encode(1)
	for _, other := range []*Scrambler{
		mustScrambler(t, testKey, "users", 64),
		mustScrambler(t, testKey[:31], "orders", 64),
		mustScrambler(t, testKey, "orders", 62),
	} {
		if text, _ := other.Encode(1); text == base {
			t.Errorf("another key, purpose or size gives the same text %q", text)
		}
	}
}

func TestScramblerErrors(t *testing.T) {
	for _, test := range []struct{ key, bits int }{{0, 64}, {15, 64}, {16, 14}, {16, 0}, {16, -2}, {16, 17}, {16, 63}, {16, 66}} {
		if s, err := NewScrambler(make([]byte, test.key), "", test.bits); s != nil || err == nil {
			t.Errorf("NewScrambler with a key of %d bytes and %d bits succeeds", test.key, test.bits)
		}
	}
	s40, s64 := mustScrambler(t, testKey, "", 40), mustScrambler(t, testKey, "", 64)
	for _, id := range []int64{-1, 1 << 40, math.MaxInt64, math.MinInt64} {
		if text, err := s40.Encode(id); text != "" || !errors.Is(err, ErrRange) {
			t.Errorf("Encode(%d) = %q, %v", id, text, err)
		}
	}
	for _, text := range []string{"", "0", "000000000000", "00000000000000", "g000000000000", "000000000000u", "000000000000A", "00000000000-0", "000000000000\xff"} {
		if id, err := s64.Decode(text); id != 0 || !errors.Is(err, ErrSyntax) {
			t.Errorf("Decode(%q) = %d, %v", text, id, err)
		}
	}
	if _, err := s64.Decode("fzzzzzzzzzzzz"); err != nil {
		t.Errorf("the largest text: %v", err)
	}
}

func TestScramblerKeepsNoReference(t *testing.T) {
	key := bytes.Clone(testKey)
	s := mustScrambler(t, key, "", 64)
	before, _ := s.Encode(1)
	clear(key)
	if after, _ := s.Encode(1); after != before {
		t.Error("changing the key slice changed the texts")
	}
}

func TestScramblerConcurrent(t *testing.T) {
	s := mustScrambler(t, testKey, "", 64)
	var wg sync.WaitGroup
	for g := range int64(8) {
		wg.Go(func() {
			for i := range int64(500) {
				id := g*1000 + i
				text, _ := s.Encode(id)
				if got, err := s.Decode(text); got != id || err != nil {
					t.Errorf("Decode(%q) = %d, %v, want %d", text, got, err, id)
				}
			}
		})
	}
	wg.Wait()
}

func FuzzScrambler(f *testing.F) {
	f.Add("0000000000000", int64(1), 64)
	f.Add("00000000", int64(-1), 40)
	f.Add("1zzz", int64(1<<16), 16)
	f.Fuzz(func(t *testing.T, text string, id int64, size int) {
		size = 16 + 2*int(uint(size)%25)
		s := mustScrambler(t, testKey, "fuzz", size)
		if got, err := s.Decode(text); err == nil {
			if back, err := s.Encode(got); back != text || err != nil {
				t.Fatalf("%d bits: %q came back as %q, %v", size, text, back, err)
			}
		} else if !errors.Is(err, ErrSyntax) {
			t.Fatal(err)
		}
		encoded, err := s.Encode(id)
		if inside := size == 64 || id >= 0 && id < 1<<size; inside != (err == nil) {
			t.Fatalf("%d bits: Encode(%d): %v", size, id, err)
		}
		if err != nil {
			return
		}
		if got, err := s.Decode(encoded); got != id || err != nil {
			t.Fatalf("%d bits: Decode(%q) = %d, %v, want %d", size, encoded, got, err, id)
		}
	})
}
