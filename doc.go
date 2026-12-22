// Package mark makes and reads the identifiers that people and other systems
// see: typed IDs with a prefix, short codes to type, public forms of integer
// IDs, and check digits.
//
// # Typed IDs
//
// An [ID] is a UUID with a [Kind], such as pay_01h455vb4pex5vsknk084sn02q. The
// kind is part of the Go type, so a payment ID does not compile where a user
// ID is wanted, and part of the text, so [Parse] rejects it at run time. The
// text follows the TypeID specification, version 0.3.0. [New] makes IDs that
// sort by creation time. IDs work with encoding/json, database/sql and
// log/slog. [EncodeTypeID] and [DecodeTypeID] handle IDs whose kind is not
// known in advance.
//
// # Codes
//
// A [CodeFormat] makes random codes in Crockford's base 32, such as 7ZQK-M3XA,
// and reads them back in the many ways people type them.
//
// # Scrambled integers
//
// A [Scrambler] maps int64 IDs to texts under a key and back, so that public
// IDs reveal neither counts nor order. It is obfuscation, not encryption or
// authorization.
//
// # Check digits
//
// [WithLuhn], [VerifyLuhn], [WithVerhoeff] and [VerifyVerhoeff] append and
// verify the check digit of a string of digits.
//
// None of these identifiers is a secret. The package has no mutable state, and
// everything in it is safe for concurrent use as long as nothing decodes into
// an ID that another goroutine uses.
package mark
