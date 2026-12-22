package mark

import "fmt"

// WithLuhn returns digits with their Luhn check digit appended. Payment card
// numbers and IMEIs end in one. It catches every wrong digit and every swap of
// neighbours except 09 and 90.
//
// It fails with [ErrSyntax] if digits is empty or has anything but the ASCII
// digits 0 to 9. Like the other check digit functions it reads the text once
// and sets no limit on its length.
func WithLuhn(digits string) (string, error) {
	if err := checkDigits(digits, 1); err != nil {
		return "", err
	}
	// The check digit takes the last place, so the last digit is doubled.
	return digits + string(rune('0'+(10-luhnSum(digits, true))%10)), nil
}

// VerifyLuhn checks digits that end in a Luhn check digit. It fails with
// [ErrCheck] if the check digit does not match, and with [ErrSyntax] if there
// are fewer than two characters or any is not an ASCII digit; remove spaces
// and hyphens first.
//
// A match means that the number was probably typed correctly, not that it
// exists: one random number in ten matches.
func VerifyLuhn(digits string) error {
	if err := checkDigits(digits, 2); err != nil {
		return err
	}
	if luhnSum(digits, false) != 0 {
		return ErrCheck
	}
	return nil
}

// WithVerhoeff returns digits with their Verhoeff check digit appended. It
// catches every wrong digit and every swap of neighbours, which makes it the
// better choice for numbers of your own; use Luhn where a standard asks for it.
//
// It fails with [ErrSyntax] if digits is empty or has anything but the ASCII
// digits 0 to 9.
func WithVerhoeff(digits string) (string, error) {
	if err := checkDigits(digits, 1); err != nil {
		return "", err
	}
	return digits + string(rune('0'+verhoeffInverse[verhoeffSum(digits, 1)])), nil
}

// VerifyVerhoeff checks digits that end in a Verhoeff check digit. It fails in
// the same way as [VerifyLuhn].
func VerifyVerhoeff(digits string) error {
	if err := checkDigits(digits, 2); err != nil {
		return err
	}
	if verhoeffSum(digits, 0) != 0 {
		return ErrCheck
	}
	return nil
}

func checkDigits(s string, atLeast int) error {
	if len(s) < atLeast {
		return fmt.Errorf("%w: want at least %d digits", ErrSyntax, atLeast)
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return fmt.Errorf("%w: character %d is not a digit", ErrSyntax, i+1)
		}
	}
	return nil
}

// luhnSum returns the Luhn sum of s modulo 10. Every second digit from the
// right is doubled, starting with the last if double is set.
func luhnSum(s string, double bool) int {
	sum := 0
	for i := len(s) - 1; i >= 0; i-- {
		d := int(s[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum = (sum + d) % 10
		double = !double
	}
	return sum
}

// verhoeffSum combines the digits of s from the right in the dihedral group
// D5, each permuted by its place. The last digit is at the given place.
func verhoeffSum(s string, place int) byte {
	var sum byte
	for i := len(s) - 1; i >= 0; i-- {
		sum = verhoeffProduct[sum][verhoeffPermutation[place%8][s[i]-'0']]
		place++
	}
	return sum
}

var (
	verhoeffProduct = [10][10]byte{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
		{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
		{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
		{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
		{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
		{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
		{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
		{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
	}
	verhoeffPermutation = [8][10]byte{
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
		{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
		{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
		{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
		{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
		{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
		{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
	}
	verhoeffInverse = [10]byte{0, 4, 3, 2, 1, 5, 6, 7, 8, 9}
)
