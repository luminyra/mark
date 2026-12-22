package mark

import (
	"database/sql/driver"
	"fmt"
	"time"
	"uuid"
)

// Kind declares a kind of ID by its prefix. Declare one type per kind, and
// usually an alias for its ID:
//
//	type Payment struct{}
//
//	func (Payment) Prefix() string { return "pay" }
//
//	type PaymentID = mark.ID[Payment]
//
// A domain type can be its own Kind, even if it has a field of its own ID
// type.
//
// Use a concrete type that is not a pointer: Prefix is called on its zero
// value. It must always return the same text: 1 to 63 characters of a to z and underscore, starting and ending
// with a letter. Three letters or more read best. Any other prefix is a
// programming error, and the first [New], [Parse] or [FromUUID] of the kind
// panics. Two kinds must not share a prefix, or the text of one parses as the
// other.
type Kind interface {
	Prefix() string
}

// ID identifies a thing of kind K. IDs of different kinds are different types
// that neither assign nor convert to each other. An ID is 16 bytes, is
// comparable with ==, works as a map key and is safe to copy.
//
// The text of an ID is a TypeID, the prefix of its kind and 128 bits in 26
// characters, such as pay_01h455vb4pex5vsknk084sn02q. IDs of one kind sort as
// text in the order of their UUIDs, which for IDs from [New] is the order of
// creation.
//
// The zero ID means that there is no ID. Its text is empty, [ID.Value] stores
// it as NULL, and an omitzero JSON field leaves it out. [Parse] never returns
// it without an error, but decoding JSON may: a missing field and an empty
// string both leave a zero ID, so check [ID.IsZero] where one is required.
type ID[K Kind] struct {
	// The array takes no space. Its element type keeps IDs of different kinds
	// from converting to each other, and as a pointer it leaves ID comparable
	// and lets K contain an ID[K].
	_ [0]*K
	u uuid.UUID
}

// New returns a new ID made from a version 7 UUID: the current time in
// milliseconds followed by at least 62 random bits. IDs made by one process
// increase unless its clock steps back.
//
// Anyone who sees the ID can read when it was made. It is not a secret.
func New[K Kind]() ID[K] {
	return FromUUID[K](uuid.NewV7())
}

// FromUUID returns the ID with the given UUID, which may be of any version.
// The nil UUID gives the zero ID.
func FromUUID[K Kind](u uuid.UUID) ID[K] {
	prefixOf[K]()
	return ID[K]{u: u}
}

// Parse returns the ID with the given text. It accepts exactly what
// [ID.String] returns for a nonzero ID: it does not trim spaces, fold case or
// replace look-alike letters. It fails with [ErrPrefix] for an ID of another
// kind and with [ErrSyntax] for anything else, including the empty text and
// the ID with all bits zero.
//
// The 128 bits need not be a version 7 UUID, so Parse also reads IDs that
// other generators made in the same layout, such as a ULID in lower case after
// the prefix.
func Parse[K Kind](s string) (ID[K], error) {
	want := prefixOf[K]()
	prefix, u, err := DecodeTypeID(s)
	if err != nil {
		return ID[K]{}, err
	}
	if prefix != want {
		return ID[K]{}, fmt.Errorf("%w: got %q, want %q", ErrPrefix, prefix, want)
	}
	if u == uuid.Nil() {
		return ID[K]{}, fmt.Errorf("%w: all bits of the ID are zero", ErrSyntax)
	}
	return ID[K]{u: u}, nil
}

// MustParse is [Parse] for texts known to be valid, such as constants in
// tests. It panics on an error.
func MustParse[K Kind](s string) ID[K] {
	id, err := Parse[K](s)
	if err != nil {
		panic(err)
	}
	return id
}

// prefixOf returns the prefix of K. It panics if the prefix is invalid or
// empty: without one, IDs of different kinds would have the same text.
func prefixOf[K Kind]() string {
	var k K
	p := k.Prefix()
	if p == "" || !validPrefix(p) {
		panic(fmt.Sprintf("mark: %T.Prefix returns %q: a prefix must be 1 to 63 characters of a-z and _, starting and ending with a letter", k, p))
	}
	return p
}

// IsZero reports whether id is the zero ID, which means no ID.
func (id ID[K]) IsZero() bool { return id.u == uuid.Nil() }

// UUID returns the 128 bits of id as a UUID, such as for a column of type
// uuid. It is the nil UUID for the zero ID.
func (id ID[K]) UUID() uuid.UUID { return id.u }

// Time returns the creation time that the first 48 bits of id hold, to the
// millisecond. It is meaningful for IDs from [New] and for others that start
// with a Unix time in milliseconds, such as ULIDs. It is not proof of when an
// ID was made: whoever sends an ID chooses its bits.
func (id ID[K]) Time() time.Time {
	var ms int64
	for _, b := range id.u[:6] {
		ms = ms<<8 | int64(b)
	}
	return time.UnixMilli(ms)
}

// Compare returns -1, 0 or +1 as id sorts before, the same as or after other.
// The order is that of the texts, with the zero ID first.
func (id ID[K]) Compare(other ID[K]) int { return id.u.Compare(other.u) }

// String returns the text of id, or "" for the zero ID.
func (id ID[K]) String() string {
	if id.IsZero() {
		return ""
	}
	var buf [maxTypeIDLen]byte
	return string(appendTypeID(buf[:0], prefixOf[K](), id.u))
}

// AppendText appends the text of id to b, and nothing for the zero ID. It
// implements [encoding.TextAppender] and never fails.
func (id ID[K]) AppendText(b []byte) ([]byte, error) {
	if id.IsZero() {
		return b, nil
	}
	return appendTypeID(b, prefixOf[K](), id.u), nil
}

// MarshalText returns the text of id, which is empty for the zero ID. It
// implements [encoding.TextMarshaler], which encoding/json and log/slog use,
// and never fails.
func (id ID[K]) MarshalText() ([]byte, error) {
	return id.AppendText(nil)
}

// UnmarshalText sets id to the ID with the given text, as [Parse] reads it, or
// to the zero ID if the text is empty. On an error id is unchanged. It
// implements [encoding.TextUnmarshaler], which encoding/json uses.
func (id *ID[K]) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*id = ID[K]{}
		return nil
	}
	parsed, err := Parse[K](string(text))
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}

// Value returns the text of id for a text column, or nil, which is stored as
// NULL, for the zero ID. A NOT NULL column therefore rejects an ID that was
// never set. It implements [driver.Valuer].
//
// For a column of type uuid pass id.UUID().String() instead.
func (id ID[K]) Value() (driver.Value, error) {
	if id.IsZero() {
		return nil, nil
	}
	return id.String(), nil
}

// Scan sets id from a text column, as [ID.UnmarshalText] does. NULL gives the
// zero ID. On an error id is unchanged. It implements [database/sql.Scanner].
func (id *ID[K]) Scan(src any) error {
	switch src := src.(type) {
	case nil:
		*id = ID[K]{}
		return nil
	case string:
		return id.UnmarshalText([]byte(src))
	case []byte:
		return id.UnmarshalText(src)
	default:
		return fmt.Errorf("%w: cannot scan a %T into an ID", ErrSyntax, src)
	}
}
