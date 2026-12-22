package mark

import (
	"errors"
	"math"
	"math/big"
	"regexp"
	"strings"
	"testing"
)

func TestCodeNew(t *testing.T) {
	const s = "[0-9A-HJKMNP-TV-Z]"
	for _, test := range []struct {
		format CodeFormat
		bits   int
		want   string
	}{
		{CodeFormat{}, 40, s + "{8}"},
		{CodeFormat{Group: 4}, 40, s + "{4}-" + s + "{4}"},
		{CodeFormat{Symbols: 7, Group: 4, Check: true}, 35, s + "{4}-" + s + `{3}[0-9A-HJKMNP-Z*~$=]`},
		{CodeFormat{Symbols: 10, Group: 5, Check: true}, 50, s + "{5}-" + s + `{5}-[0-9A-HJKMNP-Z*~$=]`},
		{CodeFormat{Symbols: 1, Group: 100}, 5, s},
		{CodeFormat{Symbols: 64, Group: 1, Check: true}, 320, "(" + s + `-){64}[0-9A-HJKMNP-Z*~$=]`},
	} {
		re := regexp.MustCompile(`\A` + test.want + `\z`)
		if got := test.format.Bits(); got != test.bits {
			t.Errorf("%+v: Bits() = %d, want %d", test.format, got, test.bits)
		}
		for range 500 {
			code := test.format.New()
			if !re.MatchString(code) {
				t.Fatalf("%+v: New() = %q", test.format, code)
			}
			if got, err := test.format.Parse(code); got != code || err != nil {
				t.Fatalf("%+v: Parse(%q) = %q, %v", test.format, code, got, err)
			}
		}
	}
}

// TestCodeUniform checks every symbol in every position with a chi-square test
// that fails for a fair source less than once in a billion runs.
func TestCodeUniform(t *testing.T) {
	const n = 64_000
	var counts [defaultCodeSymbols][256]int
	for range n {
		code := CodeFormat{}.New()
		for i := range len(code) {
			counts[i][code[i]]++
		}
	}
	for i := range counts {
		chi := 0.0
		for _, c := range upper37[:32] {
			d := float64(counts[i][c]) - n/32
			chi += d * d / (n / 32)
		}
		if chi > 105 { // 31 degrees of freedom: p is about 1e-9 at 101
			t.Errorf("position %d: chi-square %.1f", i, chi)
		}
	}
}

func TestCodeParse(t *testing.T) {
	plain := CodeFormat{Group: 4}
	checked := CodeFormat{Symbols: 4, Check: true}
	for _, test := range []struct {
		format CodeFormat
		in     string
		want   string
		err    error
	}{
		{plain, "7ZQK-M3XA", "7ZQK-M3XA", nil},
		{plain, "7zqkm3xa", "7ZQK-M3XA", nil},
		{plain, " 7z qk--m3 xa- ", "7ZQK-M3XA", nil},
		{plain, "oOiIlL01", "0011-1101", nil},
		{plain, "7ZQK-M3X", "", ErrSyntax},
		{plain, "7ZQK-M3XAA", "", ErrSyntax},
		{plain, "7ZQK-M3XU", "", ErrSyntax},
		{plain, "7ZQK-M3X*", "", ErrSyntax},
		{plain, "7ZQK_M3XA", "", ErrSyntax},
		{plain, "7ZQK\tM3XA", "", ErrSyntax},
		{plain, "7ZQK–M3XA", "", ErrSyntax},
		{plain, "", "", ErrSyntax},
		{plain, "7ZQK-M3XA" + strings.Repeat("-", 247), "7ZQK-M3XA", nil},
		{plain, "7ZQK-M3XA" + strings.Repeat("-", 248), "", ErrSyntax},
		{checked, "00000", "00000", nil},
		{checked, "ooooo", "00000", nil},
		{checked, "0001i", "00011", nil},
		{checked, "0010*", "0010*", nil}, // 32
		{checked, "0011~", "0011~", nil},
		{checked, "0012$", "0012$", nil},
		{checked, "0013=", "0013=", nil},
		{checked, "0014u", "0014U", nil},
		{checked, "00150", "00150", nil}, // 37
		{checked, "00151", "", ErrCheck},
		{checked, "0015", "", ErrSyntax},
		{checked, "U0150", "", ErrSyntax},
		{checked, "00150-0", "", ErrSyntax},
	} {
		if got, err := test.format.Parse(test.in); got != test.want || !errors.Is(err, test.err) {
			t.Errorf("%+v: Parse(%q) = %q, %v, want %q, %v", test.format, test.in, got, err, test.want, test.err)
		}
	}
}

// TestCheckSymbol compares the check symbol with big integer arithmetic and
// makes every wrong symbol and every swap of neighbours in random codes.
func TestCheckSymbol(t *testing.T) {
	format := CodeFormat{Symbols: 20, Check: true}
	for range 200 {
		code := []byte(format.New())
		n := new(big.Int)
		for _, c := range code[:20] {
			n.Mul(n, big.NewInt(32)).Add(n, big.NewInt(int64(strings.IndexByte(upper37, c))))
		}
		if want := upper37[n.Mod(n, big.NewInt(37)).Int64()]; code[20] != want {
			t.Fatalf("%s: want the check symbol %c", code, want)
		}
		for i, original := range code {
			alphabet := upper37[:32]
			if i == 20 {
				alphabet = upper37
			}
			for _, c := range []byte(alphabet) {
				if c == original {
					continue
				}
				code[i] = c
				if _, err := format.Parse(string(code)); !errors.Is(err, ErrCheck) {
					t.Fatalf("%s with %c for %c: %v", code, c, original, err)
				}
			}
			code[i] = original
			if i < 19 && code[i] != code[i+1] {
				code[i], code[i+1] = code[i+1], code[i]
				if _, err := format.Parse(string(code)); !errors.Is(err, ErrCheck) {
					t.Fatalf("%s after a swap: %v", code, err)
				}
				code[i], code[i+1] = code[i+1], code[i]
			}
		}
	}
}

func TestInvalidCodeFormatPanics(t *testing.T) {
	for _, format := range []CodeFormat{{Symbols: -1}, {Symbols: 65}, {Group: -1}} {
		for name, f := range map[string]func(){
			"New":   func() { format.New() },
			"Bits":  func() { format.Bits() },
			"Parse": func() { _, _ = format.Parse("") },
		} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%+v: %s does not panic", format, name)
					}
				}()
				f()
			}()
		}
	}
}

// TestCollisionTable checks the numbers in the documentation of CodeFormat
// against the birthday bound.
func TestCollisionTable(t *testing.T) {
	for _, row := range []struct{ symbols, one, half float64 }{
		{6, 4_600, 39_000},
		{8, 149_000, 1_230_000},
		{10, 4_760_000, 39_500_000},
		{12, 152_000_000, 1_260_000_000},
	} {
		for p, documented := range map[float64]float64{0.01: row.one, 0.5: row.half} {
			n := math.Sqrt(-2 * math.Exp2(5*row.symbols) * math.Log1p(-p))
			if math.Abs(documented-n)/n > 0.015 {
				t.Errorf("%v symbols, %v: documented %v, computed %.0f", row.symbols, p, documented, n)
			}
		}
	}
}

func FuzzCodeParse(f *testing.F) {
	f.Add("7zqk-m3xa", 8, 4, false)
	f.Add("OOOO O", 4, 0, true)
	f.Add("0014U", 4, 3, true)
	f.Fuzz(func(t *testing.T, s string, symbols, group int, check bool) {
		format := CodeFormat{Symbols: int(uint(symbols) % 65), Group: int(uint(group) % 70), Check: check}
		code, err := format.Parse(s)

		// The same rules by string replacement.
		plain := strings.NewReplacer("-", "", " ", "", "I", "1", "L", "1", "O", "0").Replace(asciiUpper(s))
		n := format.Bits() / 5
		want := `\A[0-9A-HJKMNP-TV-Z]*\z`
		if check {
			want = `\A[0-9A-HJKMNP-TV-Z]*[0-9A-HJKMNP-Z*~$=]\z`
			n++
		}
		wellFormed := len(s) <= 256 && len(plain) == n && regexp.MustCompile(want).MatchString(plain)
		if wellFormed == errors.Is(err, ErrSyntax) {
			t.Fatalf("%+v: Parse(%q): %v, want it to be well-formed: %v", format, s, err, wellFormed)
		}
		if err != nil {
			if code != "" || !errors.Is(err, ErrSyntax) && !errors.Is(err, ErrCheck) {
				t.Fatalf("Parse(%q) = %q, %v", s, code, err)
			}
			return
		}
		if strings.ReplaceAll(code, "-", "") != plain {
			t.Fatalf("Parse(%q) = %q, want the symbols %q", s, code, plain)
		}
		if again, err := format.Parse(code); again != code || err != nil {
			t.Fatalf("Parse(%q) = %q, %v", code, again, err)
		}
	})
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'a' <= c && c <= 'z' {
			b[i] = c - 'a' + 'A'
		}
	}
	return string(b)
}
