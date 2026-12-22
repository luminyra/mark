package mark

const (
	// lower32 is Crockford's base 32 alphabet in lower case, which TypeIDs
	// and scrambled IDs use. It is in ascending ASCII order, so texts of the
	// same length sort like the numbers they encode.
	lower32 = "0123456789abcdefghjkmnpqrstvwxyz"
	// upper37 is the alphabet in upper case, which codes use, followed by the
	// five symbols that Crockford adds for the check symbol.
	upper37 = "0123456789ABCDEFGHJKMNPQRSTVWXYZ*~$=U"

	noDigit = 0xff
)

var (
	// strict32 maps the characters of lower32 to their values and all others
	// to noDigit.
	strict32 = digitTable(lower32)
	// tolerant37 maps the characters of upper37, their lower case and the
	// look-alikes I, L and O to values, and all others to noDigit.
	tolerant37 = func() [256]byte {
		t := digitTable(upper37)
		for c := byte('A'); c <= 'Z'; c++ {
			switch c {
			case 'I', 'L':
				t[c] = 1
			case 'O':
				t[c] = 0
			}
			t[c+'a'-'A'] = t[c]
		}
		return t
	}()
)

func digitTable(alphabet string) [256]byte {
	var t [256]byte
	for i := range t {
		t[i] = noDigit
	}
	for i := range len(alphabet) {
		t[alphabet[i]] = byte(i)
	}
	return t
}
