package mark

import (
	"encoding/binary"
	"fmt"
	"strings"
	"uuid"
)

const (
	maxPrefixLen = 63
	suffixLen    = 26
	maxTypeIDLen = maxPrefixLen + 1 + suffixLen
)

// EncodeTypeID returns the TypeID of prefix and u, such as
// user_01h455vb4pex5vsknk084sn02q. It is the untyped form of [ID], for tools
// that handle IDs of any kind.
//
// As the specification allows, prefix may be empty, which leaves out the
// underscore as well, and u may be any UUID, including the nil UUID. A prefix
// is at most 63 characters of a to z and underscore, and starts and ends with
// a letter; any other prefix is an [ErrSyntax].
func EncodeTypeID(prefix string, u uuid.UUID) (string, error) {
	if !validPrefix(prefix) {
		return "", fmt.Errorf("%w: the prefix must be at most 63 characters of a-z and _, starting and ending with a letter", ErrSyntax)
	}
	return string(appendTypeID(make([]byte, 0, maxTypeIDLen), prefix, u)), nil
}

// DecodeTypeID splits a TypeID of any kind into its prefix and UUID. It
// accepts exactly the texts that [EncodeTypeID] returns and fails with
// [ErrSyntax] for all others. The UUID may be any 128 bits: the version is not
// checked.
//
// Use [Parse] where one kind of ID is expected.
func DecodeTypeID(s string) (prefix string, u uuid.UUID, err error) {
	if len(s) < suffixLen || len(s) > maxTypeIDLen {
		return "", uuid.UUID{}, fmt.Errorf("%w: a TypeID has 26 to 90 characters", ErrSyntax)
	}
	cut := len(s) - suffixLen
	if cut > 0 {
		prefix = s[:cut-1]
		if s[cut-1] != '_' || prefix == "" || !validPrefix(prefix) {
			return "", uuid.UUID{}, fmt.Errorf("%w: malformed TypeID prefix", ErrSyntax)
		}
	}
	suffix := s[cut:]
	if suffix[0] > '7' {
		return "", uuid.UUID{}, fmt.Errorf("%w: a TypeID suffix starts with 0 to 7", ErrSyntax)
	}
	var hi, lo uint64
	for i := range suffixLen {
		d := strict32[suffix[i]]
		if d == noDigit {
			return "", uuid.UUID{}, fmt.Errorf("%w: a TypeID suffix has only digits and lowercase letters without i, l, o and u", ErrSyntax)
		}
		hi = hi<<5 | lo>>59
		lo = lo<<5 | uint64(d)
	}
	binary.BigEndian.PutUint64(u[:8], hi)
	binary.BigEndian.PutUint64(u[8:], lo)
	return prefix, u, nil
}

// appendTypeID appends the TypeID of a valid prefix and u to b.
func appendTypeID(b []byte, prefix string, u uuid.UUID) []byte {
	if prefix != "" {
		b = append(b, prefix...)
		b = append(b, '_')
	}
	hi, lo := binary.BigEndian.Uint64(u[:8]), binary.BigEndian.Uint64(u[8:])
	var suffix [suffixLen]byte
	for i := suffixLen - 1; i >= 0; i-- {
		suffix[i] = lower32[lo&31]
		lo = lo>>5 | hi<<59
		hi >>= 5
	}
	return append(b, suffix[:]...)
}

// validPrefix reports whether s matches ^([a-z]([a-z_]{0,61}[a-z])?)?$.
func validPrefix(s string) bool {
	if len(s) > maxPrefixLen || strings.HasPrefix(s, "_") || strings.HasSuffix(s, "_") {
		return false
	}
	for i := range len(s) {
		if c := s[i]; (c < 'a' || c > 'z') && c != '_' {
			return false
		}
	}
	return true
}
