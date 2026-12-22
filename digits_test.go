package mark

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

var schemes = map[string]struct {
	with   func(string) (string, error)
	verify func(string) error
}{
	"Luhn":     {WithLuhn, VerifyLuhn},
	"Verhoeff": {WithVerhoeff, VerifyVerhoeff},
}

func TestCheckDigitVectors(t *testing.T) {
	for _, test := range []struct{ scheme, want string }{
		{"Luhn", "79927398713"},       // the usual worked example
		{"Luhn", "17893729974"},       // Wikipedia, Luhn algorithm
		{"Luhn", "4111111111111111"},  // test card numbers
		{"Luhn", "378282246310005"},   //
		{"Luhn", "5555555555554444"},  //
		{"Luhn", "490154203237518"},   // Wikipedia, IMEI
		{"Luhn", "00"},                //
		{"Verhoeff", "2363"},          // Wikipedia, Verhoeff algorithm
		{"Verhoeff", "123451"},        // Rosetta Code, Verhoeff algorithm
		{"Verhoeff", "1234567890120"}, //
		{"Verhoeff", "1428570"},       // Wikibooks, Verhoeff algorithm
	} {
		s := schemes[test.scheme]
		payload := test.want[:len(test.want)-1]
		if got, err := s.with(payload); got != test.want || err != nil {
			t.Errorf("With%s(%q) = %q, %v, want %q", test.scheme, payload, got, err, test.want)
		}
		for d := range 10 {
			text := fmt.Sprint(payload, d)
			if err := s.verify(text); (err == nil) != (text == test.want) || err != nil && !errors.Is(err, ErrCheck) {
				t.Errorf("Verify%s(%q) = %v", test.scheme, text, err)
			}
		}
	}
}

func TestCheckDigitSyntax(t *testing.T) {
	for name, s := range schemes {
		for _, text := range []string{"", "x", "12a4", "12 4", "12-4", "-124", "１２３", "12\x00", "12/", "12:"} {
			if got, err := s.with(text); got != "" || !errors.Is(err, ErrSyntax) {
				t.Errorf("With%s(%q) = %q, %v", name, text, got, err)
			}
			if err := s.verify(text); !errors.Is(err, ErrSyntax) {
				t.Errorf("Verify%s(%q) = %v", name, text, err)
			}
		}
		if err := s.verify("0"); !errors.Is(err, ErrSyntax) {
			t.Errorf("Verify%s of one digit = %v", name, err)
		}
	}
}

// TestCheckDigitDetection makes every single wrong digit and every swap of
// neighbours in all numbers of 1 to 4 digits with a check digit, and compares
// what goes unnoticed with what is documented.
func TestCheckDigitDetection(t *testing.T) {
	for name, s := range schemes {
		for width, limit := 1, 10; width <= 4; width, limit = width+1, limit*10 {
			for n := range limit {
				text, err := s.with(fmt.Sprintf("%0*d", width, n))
				if err != nil {
					t.Fatal(err)
				}
				if err := s.verify(text); err != nil {
					t.Fatalf("Verify%s(%q) = %v", name, text, err)
				}
				b := []byte(text)
				for i, original := range b {
					for c := byte('0'); c <= '9'; c++ {
						b[i] = c
						if err := s.verify(string(b)); (err == nil) != (c == original) {
							t.Fatalf("Verify%s(%q), from %q: %v", name, b, text, err)
						}
					}
					b[i] = original
					if i+1 == len(b) || b[i] == b[i+1] {
						continue
					}
					pair := text[i : i+2]
					b[i], b[i+1] = b[i+1], b[i]
					missed := name == "Luhn" && (pair == "09" || pair == "90")
					if err := s.verify(string(b)); (err == nil) != missed {
						t.Fatalf("Verify%s(%q), from %q: %v", name, b, text, err)
					}
					b[i], b[i+1] = b[i+1], b[i]
				}
			}
		}
	}
}

// d5 composes two elements of the dihedral group of the pentagon: 0 to 4 are
// rotations and 5 to 9 reflections.
func d5(a, b int) int {
	switch {
	case a < 5 && b < 5:
		return (a + b) % 5
	case a < 5:
		return 5 + (a+b-5)%5
	case b < 5:
		return 5 + (a-5-b+5)%5
	default:
		return (a - b + 5) % 5
	}
}

// TestVerhoeffTables derives the tables from the group and Verhoeff's
// permutation instead of trusting the typing.
func TestVerhoeffTables(t *testing.T) {
	for a := range 10 {
		for b := range 10 {
			if got := int(verhoeffProduct[a][b]); got != d5(a, b) {
				t.Errorf("product of %d and %d is %d, want %d", a, b, got, d5(a, b))
			}
		}
		if d5(a, int(verhoeffInverse[a])) != 0 {
			t.Errorf("inverse of %d is %d", a, verhoeffInverse[a])
		}
		want := a
		for place := range 8 {
			if got := int(verhoeffPermutation[place][a]); got != want {
				t.Errorf("place %d permutes %d to %d, want %d", place, a, got, want)
			}
			want = []int{1, 5, 7, 6, 2, 8, 3, 0, 9, 4}[want]
		}
	}
}

func FuzzCheckDigits(f *testing.F) {
	for _, s := range []string{"7992739871", "236", "", "0", "12a", strings.Repeat("9", 300)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		digits := s != "" && strings.Trim(s, "0123456789") == "" && !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
		for name, scheme := range schemes {
			text, err := scheme.with(s)
			if digits != (err == nil) || err != nil && !errors.Is(err, ErrSyntax) {
				t.Fatalf("With%s(%q): %v", name, s, err)
			}
			if err := scheme.verify(s); digits && len(s) > 1 == errors.Is(err, ErrSyntax) || !digits && !errors.Is(err, ErrSyntax) {
				t.Fatalf("Verify%s(%q): %v", name, s, err)
			}
			if !digits {
				continue
			}
			matches := 0
			for d := range 10 {
				if scheme.verify(fmt.Sprint(s, d)) == nil {
					matches++
				}
			}
			if err := scheme.verify(text); err != nil || matches != 1 {
				t.Fatalf("Verify%s(%q): %v, with %d matching digits", name, text, err, matches)
			}
		}
	})
}
