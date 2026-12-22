package mark

import (
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"
	"uuid"
)

type user struct{}

func (user) Prefix() string { return "user" }

// payment is its own kind and holds an ID of that kind.
type payment struct {
	ID    ID[payment]
	Notes []string // makes the kind itself not comparable
}

func (payment) Prefix() string { return "pay" }

type (
	emptyKind struct{}
	badKind   struct{}
)

func (emptyKind) Prefix() string { return "" }
func (badKind) Prefix() string   { return "Pay" }

var (
	_ encoding.TextAppender    = ID[user]{}
	_ encoding.TextMarshaler   = ID[user]{}
	_ encoding.TextUnmarshaler = (*ID[user])(nil)
	_ driver.Valuer            = ID[user]{}
	_ sql.Scanner              = (*ID[user])(nil)
)

const (
	sampleText = "pay_01h455vb4pex5vsknk084sn02q"
	sampleUUID = "01890a5d-ac96-774b-bcce-b302099a8057"
)

func TestNew(t *testing.T) {
	seen := map[ID[payment]]bool{}
	var previous ID[payment]
	for range 10_000 {
		id := New[payment]()
		if seen[id] {
			t.Fatalf("duplicate %v", id)
		}
		seen[id] = true
		if id.UUID()[6]>>4 != 7 || id.UUID()[8]>>6 != 0b10 {
			t.Fatalf("%v is not a version 7 UUID", id.UUID())
		}
		if previous.Compare(id) != -1 || id.Compare(previous) != 1 || id.Compare(id) != 0 {
			t.Fatalf("%v and %v do not increase", previous, id)
		}
		if previous.String() >= id.String() {
			t.Fatalf("texts %v and %v do not increase", previous, id)
		}
		got, err := Parse[payment](id.String())
		if err != nil || got != id {
			t.Fatalf("Parse(%q) = %v, %v", id, got, err)
		}
		previous = id
	}
}

func TestTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(1234 * time.Millisecond)
		if got, want := New[user]().Time(), time.Now(); !got.Equal(want) {
			t.Errorf("Time() = %v, want %v", got, want)
		}
	})
	if got := MustParse[payment](sampleText).Time().UnixMilli(); got != 0x01890a5dac96 {
		t.Errorf("Time() = %x", got)
	}
}

func TestParse(t *testing.T) {
	id, err := Parse[payment](sampleText)
	if err != nil || id.UUID() != uuid.MustParse(sampleUUID) || id.String() != sampleText {
		t.Fatalf("Parse = %v (%v), %v", id, id.UUID(), err)
	}
	if FromUUID[payment](uuid.MustParse(sampleUUID)) != id {
		t.Error("FromUUID and Parse disagree")
	}
	suffix := strings.TrimPrefix(sampleText, "pay_")
	for _, test := range []struct {
		text string
		want error
	}{
		{"user_" + suffix, ErrPrefix},
		{"pa_" + suffix, ErrPrefix},
		{"pay_pay_" + suffix, ErrPrefix},
		{suffix, ErrPrefix},
		{"", ErrSyntax},
		{"pay", ErrSyntax},
		{"pay_", ErrSyntax},
		{"pay" + suffix, ErrSyntax},
		{"pay-" + suffix, ErrSyntax},
		{"_" + suffix, ErrSyntax},
		{"PAY_" + suffix, ErrSyntax},
		{" " + sampleText, ErrSyntax},
		{sampleText + "\n", ErrSyntax},
		{strings.ToUpper(sampleText), ErrSyntax},
		{"pay_" + strings.Repeat("0", 26), ErrSyntax},
		{"pay_8" + strings.Repeat("0", 25), ErrSyntax},
		{sampleUUID, ErrSyntax},
		{strings.Repeat("a", 1<<20), ErrSyntax},
	} {
		got, err := Parse[payment](test.text)
		if !errors.Is(err, test.want) || !got.IsZero() {
			t.Errorf("Parse(%.40q) = %v, %v, want %v", test.text, got, err, test.want)
		}
		if err != nil && len(err.Error()) > 200 {
			t.Errorf("Parse(%.40q): error of %d bytes", test.text, len(err.Error()))
		}
	}
}

// timeRandomID makes an ID as many services do: 48 bits of milliseconds and 80
// random bits, the layout of a ULID, in lowercase Crockford base 32 packed from
// the right. It sets no UUID version.
func timeRandomID(prefix string) (string, [16]byte) {
	var b [16]byte
	ms := uint64(time.Now().UnixMilli())
	for i := range 6 {
		b[i] = byte(ms >> (40 - 8*i))
	}
	_, _ = rand.Read(b[6:])
	out := make([]byte, 26)
	var acc uint64
	bits, j := 0, 25
	for i := 15; i >= 0; i-- {
		acc |= uint64(b[i]) << bits
		bits += 8
		for bits >= 5 && j >= 0 {
			out[j] = "0123456789abcdefghjkmnpqrstvwxyz"[acc&31]
			acc >>= 5
			bits -= 5
			j--
		}
	}
	if j >= 0 {
		out[j] = "0123456789abcdefghjkmnpqrstvwxyz"[acc&31]
	}
	return prefix + string(out), b
}

func TestParseOtherGenerators(t *testing.T) {
	versions := map[byte]bool{}
	for range 5_000 {
		text, bits := timeRandomID("pay_")
		id, err := Parse[payment](text)
		if err != nil || id.UUID() != uuid.UUID(bits) || id.String() != text {
			t.Fatalf("Parse(%q) = %v (%v), %v, want %x", text, id, id.UUID(), err, bits)
		}
		if age := time.Since(id.Time()); age < 0 || age > time.Minute {
			t.Fatalf("%q is %v old", text, age)
		}
		versions[bits[6]>>4] = true
	}
	if len(versions) != 16 {
		t.Errorf("saw %d of 16 version nibbles", len(versions))
	}
	// The example of the ULID specification.
	const ulid = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	id, err := Parse[payment]("pay_" + strings.ToLower(ulid))
	if err != nil || strings.ToUpper(strings.TrimPrefix(id.String(), "pay_")) != ulid {
		t.Errorf("ULID: %v, %v", id, err)
	}
}

func TestZeroID(t *testing.T) {
	var id ID[payment]
	if !id.IsZero() || id.String() != "" || id.UUID() != uuid.Nil() {
		t.Errorf("zero ID: %v, %q, %v", id.IsZero(), id, id.UUID())
	}
	if FromUUID[payment](uuid.Nil()) != id {
		t.Error("the nil UUID does not give the zero ID")
	}
	if v, err := id.Value(); v != nil || err != nil {
		t.Errorf("Value() = %v, %v", v, err)
	}
	if b, err := id.AppendText([]byte("x")); string(b) != "x" || err != nil {
		t.Errorf("AppendText = %q, %v", b, err)
	}
	if New[payment]().IsZero() {
		t.Error("a new ID is zero")
	}
}

func TestJSON(t *testing.T) {
	type record struct {
		ID    ID[payment]         `json:"id"`
		Payer ID[user]            `json:"payer,omitzero"`
		By    map[ID[payment]]int `json:"by,omitempty"`
	}
	id := MustParse[payment](sampleText)
	for _, test := range []struct {
		in   record
		want string
	}{
		{record{ID: id, By: map[ID[payment]]int{id: 1}}, `{"id":"` + sampleText + `","by":{"` + sampleText + `":1}}`},
		{record{}, `{"id":""}`},
	} {
		b, err := json.Marshal(test.in)
		if err != nil || string(b) != test.want {
			t.Fatalf("Marshal = %s, %v, want %s", b, err, test.want)
		}
		var out record
		if err := json.Unmarshal(b, &out); err != nil || out.ID != test.in.ID || out.By[id] != test.in.By[id] {
			t.Errorf("Unmarshal(%s) = %+v, %v", b, out, err)
		}
	}
	out := record{ID: id}
	if err := json.Unmarshal([]byte(`{"payer":"`+sampleText+`"}`), &out); !errors.Is(err, ErrPrefix) {
		t.Errorf("a payment ID as payer: %v", err)
	}
	for _, bad := range []string{`{"id":7}`, `{"id":"x"}`, `{"id":"` + sampleText + ` "}`} {
		out := record{ID: id}
		if err := json.Unmarshal([]byte(bad), &out); err == nil || out.ID != id {
			t.Errorf("Unmarshal(%s) = %v, %v", bad, out.ID, err)
		}
	}
}

func TestSQL(t *testing.T) {
	id := MustParse[payment](sampleText)
	if v, err := id.Value(); v != sampleText || err != nil {
		t.Errorf("Value() = %v, %v", v, err)
	}
	for _, test := range []struct {
		src  any
		want ID[payment]
		err  error
	}{
		{sampleText, id, nil},
		{[]byte(sampleText), id, nil},
		{nil, ID[payment]{}, nil},
		{"", ID[payment]{}, nil},
		{"user" + sampleText[3:], New[payment](), ErrPrefix},
		{sampleUUID, New[payment](), ErrSyntax},
		{int64(7), New[payment](), ErrSyntax},
	} {
		got := test.want // on an error the ID must stay as it was
		if test.err == nil {
			got = New[payment]()
		}
		if err := got.Scan(test.src); !errors.Is(err, test.err) || got != test.want {
			t.Errorf("Scan(%v) = %v, %v, want %v, %v", test.src, got, err, test.want, test.err)
		}
	}
}

func TestInvalidKindPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"New":       func() { New[emptyKind]() },
		"FromUUID":  func() { FromUUID[badKind](uuid.NewV7()) },
		"Parse":     func() { _, _ = Parse[badKind](sampleText) },
		"Scan":      func() { _ = new(ID[emptyKind]).Scan(sampleText) },
		"MustParse": func() { MustParse[payment]("pay_") },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			f()
		})
	}
}

func TestIDSize(t *testing.T) {
	if n := unsafe.Sizeof(ID[payment]{}); n != 16 {
		t.Errorf("an ID has %d bytes", n)
	}
}

// TestKindsDoNotMix type-checks snippets against the package to prove that the
// compiler keeps kinds apart.
func TestKindsDoNotMix(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	config := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	for _, test := range []struct {
		body string
		ok   bool
	}{
		{"wantUser(New[snippetUser]())", true},
		{"wantUser(New[snippetPayment]())", false},
		{"wantUser(ID[snippetUser](New[snippetPayment]()))", false},
		{"_ = New[snippetUser]() == New[snippetUser]()", true},
		{"_ = New[snippetUser]() == New[snippetPayment]()", false},
		{"New[snippetUser]().Compare(New[snippetPayment]())", false},
		{`wantUser("user_01h455vb4pex5vsknk084sn02q")`, false},
		{"New[int]()", false},
	} {
		snippet, err := parser.ParseFile(fset, "snippet.go", fmt.Sprintf(`package mark
			type snippetUser struct{}
			func (snippetUser) Prefix() string { return "user" }
			type snippetPayment struct{}
			func (snippetPayment) Prefix() string { return "pay" }
			func wantUser(ID[snippetUser]) {}
			func snippet() { %s }`, test.body), 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = config.Check("mark", fset, append(slices.Clone(files), snippet), nil)
		if (err == nil) != test.ok {
			t.Errorf("%s: %v, want it to compile: %v", test.body, err, test.ok)
		}
	}
}

func FuzzIDText(f *testing.F) {
	f.Add([]byte(sampleText))
	f.Add([]byte("user_01h455vb4pex5vsknk084sn02q"))
	f.Add([]byte("pay_00000000000000000000000000"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, text []byte) {
		before := MustParse[payment](sampleText)
		id := before
		err := id.UnmarshalText(text)
		if err != nil {
			if !errors.Is(err, ErrSyntax) && !errors.Is(err, ErrPrefix) {
				t.Fatalf("unexpected error %v", err)
			}
			if id != before {
				t.Fatal("a failed UnmarshalText changed the ID")
			}
			return
		}
		if out, err := id.MarshalText(); err != nil || string(out) != string(text) {
			t.Fatalf("%q came back as %q, %v", text, out, err)
		}
	})
}
