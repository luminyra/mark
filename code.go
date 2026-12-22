package mark

import (
	"crypto/rand"
	"fmt"
)

const (
	defaultCodeSymbols = 8
	maxCodeSymbols     = 64
	maxCodeText        = 256
)

// CodeFormat describes short codes that people read out and type, such as
// order numbers and invitations: 7ZQK-M3XA. The symbols are Crockford's base
// 32, the digits and the letters without I, L, O and U, and carry 5 random
// bits each. The zero value has 8 symbols, 40 bits, without groups or a check
// symbol.
//
// Codes are random, not unique: keep them under a unique constraint and draw
// another on a conflict. Without that, this is how many codes make a first
// collision 1% and 50% likely:
//
//	Symbols  Bits  1%           50%
//	6        30    4,600        39,000
//	8        40    149,000      1,230,000
//	10       50    4,760,000    39,500,000
//	12       60    152,000,000  1,260,000,000
//
// With the constraint, a new code conflicts with a chance of the number of
// codes in use divided by 2 to the power of Bits, so far more can be issued.
// That fraction is also the chance that a guess hits some code, so a short
// code alone is not a secret: limit attempts, let codes expire, and use a long
// random key where possession alone must grant access.
//
// Changing the format of codes already issued makes Parse reject them or
// return another text, so keep one CodeFormat per use. An invalid format, with
// a negative field or more than 64 symbols, is a programming error, and its
// methods panic. A CodeFormat is a plain value and safe for concurrent use.
type CodeFormat struct {
	// Symbols is the number of random symbols, up to 64. Zero means 8.
	Symbols int
	// Group puts a hyphen after every Group symbols, counting the check
	// symbol. Zero means no hyphens.
	Group int
	// Check appends Crockford's check symbol, the value of the code modulo
	// 37. It catches every wrong symbol and every swap of two neighbouring
	// random symbols before a lookup. It can be one of * ~ $ = U besides the
	// usual symbols. It adds no randomness: anyone can compute it.
	Check bool
}

// symbols returns the number of random symbols and panics if f is invalid.
func (f CodeFormat) symbols() int {
	if f.Symbols < 0 || f.Symbols > maxCodeSymbols || f.Group < 0 {
		panic(fmt.Sprintf("mark: invalid %+v: Symbols must be 0 to 64 and Group not negative", f))
	}
	if f.Symbols == 0 {
		return defaultCodeSymbols
	}
	return f.Symbols
}

// Bits returns the number of random bits in a code, 5 for each symbol.
func (f CodeFormat) Bits() int { return 5 * f.symbols() }

// New returns a random code from crypto/rand, in upper case.
func (f CodeFormat) New() string {
	var buf [maxCodeSymbols]byte
	values := buf[:f.symbols()]
	_, _ = rand.Read(values) // never fails
	for i := range values {
		values[i] &= 31
	}
	return f.text(values)
}

// Parse reads a code as a person may type it and returns it as [CodeFormat.New]
// wrote it, ready to compare or look up. It ignores case, hyphens and spaces
// anywhere, and takes I and L for 1 and O for 0. It fails with [ErrSyntax] for
// any other character, for a wrong number of symbols and for text over 256
// bytes, and with [ErrCheck] if the check symbol does not match.
//
// A code that parses is well-formed. Whether it was issued is for the lookup
// to say.
func (f CodeFormat) Parse(s string) (string, error) {
	n := f.symbols()
	want := n
	if f.Check {
		want++
	}
	if len(s) > maxCodeText {
		return "", fmt.Errorf("%w: the code is too long", ErrSyntax)
	}
	var values [maxCodeSymbols + 1]byte
	got := 0
	for i := range len(s) {
		if s[i] == '-' || s[i] == ' ' {
			continue
		}
		v := tolerant37[s[i]]
		if got == want {
			return "", fmt.Errorf("%w: a code has %d symbols, got more", ErrSyntax, want)
		}
		if v == noDigit || v >= 32 && got < n {
			return "", fmt.Errorf("%w: symbol %d cannot be part of a code", ErrSyntax, got+1)
		}
		values[got] = v
		got++
	}
	if got != want {
		return "", fmt.Errorf("%w: a code has %d symbols, got %d", ErrSyntax, want, got)
	}
	if f.Check && values[n] != checkSymbol(values[:n]) {
		return "", ErrCheck
	}
	return f.text(values[:n]), nil
}

// text writes the symbols with the given values, the check symbol and the
// hyphens.
func (f CodeFormat) text(values []byte) string {
	var buf [2 * (maxCodeSymbols + 1)]byte
	b := buf[:0]
	for i, v := range values {
		if f.Group > 0 && i > 0 && i%f.Group == 0 {
			b = append(b, '-')
		}
		b = append(b, upper37[v])
	}
	if f.Check {
		if f.Group > 0 && len(values)%f.Group == 0 {
			b = append(b, '-')
		}
		b = append(b, upper37[checkSymbol(values)])
	}
	return string(b)
}

// checkSymbol returns the number whose base 32 digits are values, modulo 37.
func checkSymbol(values []byte) byte {
	sum := 0
	for _, v := range values {
		sum = (sum*32 + int(v)) % 37
	}
	return byte(sum)
}
