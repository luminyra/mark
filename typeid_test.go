package mark

import (
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"regexp"
	"strings"
	"testing"
	"uuid"
)

func readVectors[T any](t *testing.T, name string) []T {
	t.Helper()
	b, err := os.ReadFile("testdata/typeid/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var vectors []T
	if err := json.Unmarshal(b, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) == 0 {
		t.Fatal("no vectors")
	}
	return vectors
}

func TestTypeIDValidVectors(t *testing.T) {
	type vector struct{ Name, TypeID, Prefix, UUID string }
	for _, v := range readVectors[vector](t, "valid.json") {
		t.Run(v.Name, func(t *testing.T) {
			u := uuid.MustParse(v.UUID)
			if got, err := EncodeTypeID(v.Prefix, u); got != v.TypeID || err != nil {
				t.Errorf("EncodeTypeID = %q, %v, want %q", got, err, v.TypeID)
			}
			if prefix, got, err := DecodeTypeID(v.TypeID); prefix != v.Prefix || got != u || err != nil {
				t.Errorf("DecodeTypeID = %q, %v, %v, want %q, %v", prefix, got, err, v.Prefix, u)
			}
		})
	}
}

func TestTypeIDInvalidVectors(t *testing.T) {
	type vector struct{ Name, TypeID string }
	for _, v := range readVectors[vector](t, "invalid.json") {
		t.Run(v.Name, func(t *testing.T) {
			if prefix, u, err := DecodeTypeID(v.TypeID); !errors.Is(err, ErrSyntax) || prefix != "" || u != uuid.Nil() {
				t.Errorf("DecodeTypeID(%q) = %q, %v, %v", v.TypeID, prefix, u, err)
			}
		})
	}
}

// specPrefix is the expression in the TypeID specification.
var specPrefix = regexp.MustCompile(`\A([a-z]([a-z_]{0,61}[a-z])?)?\z`)

func TestTypeIDPrefix(t *testing.T) {
	a63 := strings.Repeat("a", 63)
	for _, prefix := range []string{
		"", "a", "ab", "a_b", "a__b", "_", "__", "_a", "a_", "A", "a1", "é", "a b", "a-b", "a\n", a63, a63 + "a", a63[:62] + "_",
	} {
		_, err := EncodeTypeID(prefix, uuid.Max())
		if ok := specPrefix.MatchString(prefix); ok != (err == nil) || err != nil && !errors.Is(err, ErrSyntax) {
			t.Errorf("EncodeTypeID(%q): %v, the specification says %v", prefix, err, ok)
		}
	}
}

func FuzzDecodeTypeID(f *testing.F) {
	for _, s := range []string{sampleText, "00000000000000000000000000", "a__b_7zzzzzzzzzzzzzzzzzzzzzzzzz", "_", "", "prefix_8zzzzzzzzzzzzzzzzzzzzzzzzz"} {
		f.Add(s)
	}
	reference := regexp.MustCompile(`\A(?:([a-z](?:[a-z_]{0,61}[a-z])?)_)?([0-7][0-9a-hjkmnp-tv-z]{25})\z`)
	f.Fuzz(func(t *testing.T, s string) {
		prefix, u, err := DecodeTypeID(s)
		m := reference.FindStringSubmatch(s)
		if (m != nil) != (err == nil) {
			t.Fatalf("DecodeTypeID(%q): %v, the reference matched %v", s, err, m != nil)
		}
		if err != nil {
			return
		}
		// The value of the suffix, computed another way.
		n := new(big.Int)
		for _, c := range m[2] {
			n.Mul(n, big.NewInt(32)).Add(n, big.NewInt(int64(strings.IndexRune(lower32, c))))
		}
		if prefix != m[1] || n.Cmp(new(big.Int).SetBytes(u[:])) != 0 {
			t.Fatalf("DecodeTypeID(%q) = %q, %v, want %q, %x", s, prefix, u, m[1], n)
		}
		if back, err := EncodeTypeID(prefix, u); back != s || err != nil {
			t.Fatalf("%q came back as %q, %v", s, back, err)
		}
	})
}
