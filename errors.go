package mark

import "errors"

// The errors of this package. Test for them with [errors.Is]. Messages say
// what is wrong with a text but do not repeat it, except for the prefix of a
// well-formed ID.
var (
	// ErrSyntax reports text that is not in the form a parser accepts: a
	// wrong length, a character outside the alphabet or a value too large.
	ErrSyntax = errors.New("mark: invalid syntax")
	// ErrPrefix reports a well-formed ID of another kind, such as a user ID
	// where a payment ID is wanted.
	ErrPrefix = errors.New("mark: wrong ID prefix")
	// ErrCheck reports a check digit or check symbol that does not match the
	// rest of the text, which usually means a typing error.
	ErrCheck = errors.New("mark: check digit or symbol does not match")
	// ErrRange reports an integer outside the domain of a [Scrambler].
	ErrRange = errors.New("mark: ID out of range")
)
