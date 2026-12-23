<img align="right" src="https://images.luminyra.dev/luminyra/github/mark/logo-v6.webp" alt="A teal tag with a red cord." width="96" height="96">

# mark

[![Go Reference](https://pkg.go.dev/badge/github.com/luminyra/mark.svg)](https://pkg.go.dev/github.com/luminyra/mark)
[![CI](https://github.com/luminyra/mark/actions/workflows/ci.yml/badge.svg)](https://github.com/luminyra/mark/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/luminyra/mark)](https://goreportcard.com/report/github.com/luminyra/mark)
[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/doc/devel/release)

mark makes and reads the identifiers that people and other systems see: the ID in a URL, the code on a receipt, the number somebody reads out on the phone. It is named after the mark that a maker puts on a thing to identify it.

- **Typed IDs.** `pay_01h455vb4pex5vsknk084sn02q` says what it names. The kind is also part of the Go type, so passing a payment ID where a user ID is wanted does not compile. IDs sort by creation time and follow the [TypeID](https://github.com/jetify-com/typeid/tree/main/spec) specification.
- **Codes to type.** Short random codes such as `7ZQK-M3XA`, with a known number of random bits. Reading them forgives case, spaces, hyphens and the letters people mistake for digits; an optional check symbol catches typing errors.
- **Scrambled integers.** Turn the sequential IDs 1, 2, 3 into `283gd396d4a40`, `bt4wsc7v8jfk1`, `19a7hzv5mv5zy` and back under a key, with nothing to store, so that public IDs show neither how many there are nor which came first.
- **Check digits.** Compute and verify Luhn and Verhoeff digits.

<p align="center"><img src="https://images.luminyra.dev/luminyra/github/mark/cover.webp" alt="A teal identification tag hangs from a parcel by a red cord." width="640"></p>

## Contents

- [When to use it](#when-to-use-it) · [Install](#install) · [Getting started](#getting-started)
- [Common tasks](#common-tasks) · [How it works](#how-it-works) · [API at a glance](#api-at-a-glance) · [Development](#development)

## When to use it

| You need | Use |
| --- | --- |
| an ID for a new resource in an API, a log or a webhook | `mark.ID` |
| a code that a person reads out, copies from paper or types | `mark.CodeFormat` |
| to publish existing integer keys without showing volume or order | `mark.Scrambler` |
| to catch typing errors in a number | `mark.WithLuhn`, `mark.WithVerhoeff` |

Use something else for these:

- **Issuing int64 IDs or sequence numbers.** [ordo](https://github.com/luminyra/ordo) issues Snowflake IDs and increasing sequence numbers, and encodes int64 IDs as plain text that sorts like the numbers. Such text reveals the order, and often the time and volume, which is what a `Scrambler` hides; pick by whether readers may know.
- **API keys, tokens and other secrets.** [seal](https://github.com/luminyra/seal) makes and verifies them. Nothing that mark makes is a secret.
- **Validating requests.** [veto](https://github.com/luminyra/veto) has rules for fields, including the Luhn check. mark's `VerifyLuhn` accepts the same strings: at least two ASCII digits whose check digit matches.
- **Plain UUIDs.** If nobody sees the ID, the standard library's `uuid` package is enough.

The reference implementation [typeid-go](https://github.com/jetify-com/typeid-go) makes the same texts as `mark.ID` and is the right choice for its integrations. [Sqids](https://sqids.org/go) also turns integers into short texts, of varying length, can put several integers in one text and has implementations in many languages; it shuffles an alphabet rather than using a key. mark does not read or write Sqids.

## Install

```sh
go get github.com/luminyra/mark@main
```

There is no released version yet, so this installs the latest commit of the main branch, and the API may still change.

Requires Go 1.27 or later. mark imports only the standard library.

## Getting started

```go
package main

import (
	"fmt"
	"log"

	"github.com/luminyra/mark"
)

type Payment struct{}

func (Payment) Prefix() string { return "pay" }

type User struct{}

func (User) Prefix() string { return "user" }

func main() {
	// A typed ID, as it arrives in a request. mark.New[Payment]() makes one.
	id, err := mark.Parse[Payment]("pay_01h455vb4pex5vsknk084sn02q")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id, id.Time().UTC().Format("2006-01-02"))
	_, err = mark.Parse[User](id.String())
	fmt.Println(err)

	// A code, as somebody types it. pickup.New() makes one.
	pickup := mark.CodeFormat{Symbols: 8, Group: 4}
	code, err := pickup.Parse("7zqk m3xo")
	fmt.Println(code, err)

	// Public texts for the sequential IDs 1 to 3.
	orders, err := mark.NewScrambler([]byte("an example key, not for real use"), "orders", 64)
	if err != nil {
		log.Fatal(err)
	}
	for n := range int64(3) {
		text, _ := orders.Encode(n + 1)
		back, _ := orders.Decode(text)
		fmt.Println(text, back)
	}

	// A check digit.
	number, _ := mark.WithVerhoeff("20261223")
	fmt.Println(number, mark.VerifyVerhoeff(number), mark.VerifyVerhoeff("202612320"))
}
```

```text
pay_01h455vb4pex5vsknk084sn02q 2023-06-30
mark: wrong ID prefix: got "pay", want "user"
7ZQK-M3X0 <nil>
283gd396d4a40 1
bt4wsc7v8jfk1 2
19a7hzv5mv5zy 3
202612239 <nil> mark: check digit or symbol does not match
```

<a href="https://images.luminyra.dev/luminyra/github/mark/demo.webp"><img src="https://images.luminyra.dev/luminyra/github/mark/demo.webp" alt="The pickup code 7zqk m3xo becomes 7ZQK-M3X0. The last letter o is read as zero." width="960"></a>

## Common tasks

### Declare the IDs of a service

A kind is a type with a `Prefix` method. An alias gives its ID a short name:

```go
type Payment struct{}

func (Payment) Prefix() string { return "pay" }

type PaymentID = mark.ID[Payment]

func Refund(ctx context.Context, id PaymentID) error { ... }

id := mark.New[Payment]()
```

A domain type can be its own kind, even with a field `ID mark.ID[Payment]`. A prefix has 1 to 63 characters of a to z and underscore, and starts and ends with a letter; digits are not allowed. An invalid prefix is a programming error, and the first `New`, `Parse` or `FromUUID` of the kind panics. mark cannot see that two kinds share a prefix, so keep the kinds of a service in one place.

IDs are 16 bytes, comparable with `==` and usable as map keys. `Compare` fits `slices.SortFunc`.

### Read IDs

```go
id, err := mark.Parse[Payment](r.PathValue("id"))
switch {
case errors.Is(err, mark.ErrPrefix): // a well-formed ID of another kind
case err != nil:                     // mark.ErrSyntax: not an ID
}
```

An ID has exactly one text. `Parse` does not trim, fold case or replace look-alike letters, so two different texts never name the same thing in a cache key or a log search. `DecodeTypeID` splits an ID of any kind into prefix and UUID, for a support tool or a router that dispatches on the prefix.

`Parse` accepts any 128 bits, not only version 7 UUIDs. It therefore reads IDs that other generators made in the same layout: a prefix, an underscore and 26 characters of lowercase Crockford base 32. Many services build them from 48 bits of milliseconds and 80 random bits, as a [ULID](https://github.com/ulid/spec) does, and these keep their order and their `Time`. What `ID.UUID` returns for them is 128 bits with an arbitrary version field, which a strict UUID consumer may reject.

### Know when there is no ID

The zero ID means that there is none, and it cannot be mistaken for a real one:

| Where | Zero ID |
| --- | --- |
| `String`, `MarshalText`, JSON | the empty string; `omitzero` leaves the field out |
| `Value` | `NULL`, so a `NOT NULL` column rejects an ID that was never set |
| `UnmarshalText`, JSON, `Scan` | read from the empty string; `Scan` also from `NULL` |
| `Parse` | an error, for the empty text and for `pay_00000000000000000000000000` |

A missing JSON field and an empty one both leave the zero ID, so check `IsZero` where an ID is required. The specification counts the ID with all bits zero as valid. The typed functions reject it, and `EncodeTypeID` and `DecodeTypeID` accept it.

### Store IDs in a database

`ID` implements `driver.Valuer` and `sql.Scanner` for a text column:

```go
_, err := db.ExecContext(ctx, `INSERT INTO payments (id, payer) VALUES ($1, $2)`, id, payer)
err = db.QueryRowContext(ctx, `SELECT payer FROM payments WHERE id = $1`, id).Scan(&payer)
```

The text is sure to sort by creation time under a bytewise collation, such as `COLLATE "C"` in PostgreSQL; other collations have orders of their own. To use a `uuid` column, store `id.UUID().String()` and rebuild the ID with `mark.FromUUID[Payment](u)`.

### Issue codes

```go
var pickup = mark.CodeFormat{Symbols: 8, Group: 4}

for {
	code := pickup.New() // 7ZQK-M3XA
	res, err := db.ExecContext(ctx, `INSERT INTO pickups (code, order_id) VALUES ($1, $2) ON CONFLICT (code) DO NOTHING`, code, order)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 1 {
		return err
	}
}
```

`Parse` turns what a person typed into the text that `New` wrote, so look codes up by its result. Changing the format changes that text, so keep one format per use.

Codes are random, not unique. Each symbol carries 5 bits, and this many codes make a first collision 1% or 50% likely:

| Symbols | Bits | 1% | 50% |
| --- | --- | --- | --- |
| 6 | 30 | 4,600 | 39,000 |
| 8 | 40 | 149,000 | 1,230,000 |
| 10 | 50 | 4,760,000 | 39,500,000 |
| 12 | 60 | 152,000,000 | 1,260,000,000 |

With a unique constraint and a retry, as above, collisions stop mattering until the codes in use fill a noticeable part of the space: with a million codes of 40 bits, one new code in about a million conflicts.

**A short code alone is not a secret.** By the same arithmetic, one guess in about a million hits one of those codes, and a script makes a million guesses quickly. Limit attempts, let codes expire and ask for a second fact, such as a name or an order number.

### Catch typing errors in codes

`Check: true` appends Crockford's check symbol. It catches every single wrong symbol and every swap of two neighbouring random symbols, and `Parse` returns `ErrCheck` without a lookup, so the form can say "please check the code" rather than "not found". It is one of 37 symbols: five in 37 codes end in `*`, `~`, `$`, `=` or `U`. It adds no randomness and proves nothing, since anyone can compute it.

### Publish integer keys

```go
orders, err := mark.NewScrambler(key, "orders", 64) // key: at least 16 random bytes from configuration

text, err := orders.Encode(order.ID) // for the URL
id, err := orders.Decode(r.PathValue("id"))
```

**This is obfuscation, not encryption or authorization.** An ID always has the same text, so texts can be compared and collected. Nothing authenticates a text: every well-formed one decodes to some integer, whether it exists or not, and one made under another key decodes to an unrelated integer. Check that the caller may see the row, just as with plain integers.

- The texts are part of your public interface. Changing the key, the purpose or the number of bits invalidates every text already given out, so there is no key rotation: keep the key as long as the links. Whoever learns the key can decode and order the IDs, but gains no access that your checks do not give.
- Give each table its own purpose. The same ID then has unrelated texts in each, so nobody can match order 7 with user 7.
- 64 bits take every int64, including Snowflake IDs, and make 13 characters. Fewer bits make shorter texts, 8 characters for 40 bits, and take IDs from 0 to 2^bits − 1; `Encode` returns `ErrRange` for others. In a small domain guesses hit: with a million rows, one text in about a million names a row at 40 bits, and one in 18 trillion at 64.

For a new table, a typed ID avoids all of this, at the price of 16 bytes per key and a visible creation time.

### Check digits

```go
number, err := mark.WithVerhoeff("20261223") // "202612239"
err = mark.VerifyVerhoeff(number)            // nil, ErrCheck or ErrSyntax
```

Both schemes catch every single wrong digit. Verhoeff also catches every swap of neighbours, while Luhn misses 09 for 90, so use Verhoeff for numbers of your own and Luhn where a standard asks for it, as for payment cards and IMEIs. Input must be ASCII digits; remove spaces and hyphens first. A matching digit means that the number was probably typed correctly, not that it exists.

## How it works

**IDs.** `ID[K]` holds the 16 bytes of a UUID and a zero-length array of `*K`. The array takes no space, but gives each kind a distinct structure, so Go permits neither assignment nor conversion between kinds. `New` uses `uuid.NewV7`: 48 bits of Unix milliseconds, then bits that keep IDs of one process increasing, then random bits. The text is the 128-bit number in base 32 with leading zeros. The alphabet is in ASCII order, so text order is number order. Anyone who sees an ID can read its creation time.

**Codes.** `New` takes one byte from `crypto/rand` per symbol and keeps 5 bits, so all symbols are equally likely. The check symbol is the code, read as a base 32 number, modulo 37. As 37 is prime and larger than the alphabet, no single change leaves the remainder as it was.

**Scrambler.** The permutation is a balanced Feistel network of 10 rounds. The number is split into two halves, and each round replaces (left, right) with (right, left XOR F(right)). Undoing a round needs only F again, so every F gives a bijection on exactly the chosen domain, with no table and no collisions. F is AES-256 of a 16-byte block, the round number from 0 in byte 0 and the half as a big-endian 32-bit number in bytes 4 to 7, cut to the first bits/2 bits of the result. The AES key is HMAC-SHA256 under your key of `github.com/luminyra/mark scrambler v1`, a zero byte, the number of bits as one byte, and the purpose. The result is written in lowercase Crockford base 32, most significant bits first, in bits/5 characters rounded up. This is enough to read the texts from another language. The network has the shape of format-preserving encryption such as FF1, but it is a construction of this library without a security proof or review, which is one more reason to treat it as obfuscation.

**Limits.** Every parser bounds its input before working on it, except the check digit functions, which read their input once and copy it at most once. Errors do not repeat the input, apart from the prefix of a well-formed ID, so they are safe to log. Everything is a value or immutable after construction and safe for concurrent use; only decoding into an `ID` writes to it.

## API at a glance

| Task | API |
| --- | --- |
| Declare a kind of ID | `Kind`, `ID` |
| Make and read IDs | `New`, `Parse`, `MustParse`, `FromUUID` |
| Inspect an ID | `ID.String`, `ID.UUID`, `ID.Time`, `ID.IsZero`, `ID.Compare` |
| Encode an ID | `ID.AppendText`, `ID.MarshalText`, `ID.UnmarshalText`, `ID.Value`, `ID.Scan` |
| Handle IDs of any kind | `EncodeTypeID`, `DecodeTypeID` |
| Codes | `CodeFormat`, `CodeFormat.New`, `CodeFormat.Parse`, `CodeFormat.Bits` |
| Scrambled integers | `NewScrambler`, `Scrambler.Encode`, `Scrambler.Decode` |
| Check digits | `WithLuhn`, `VerifyLuhn`, `WithVerhoeff`, `VerifyVerhoeff` |
| Errors | `ErrSyntax`, `ErrPrefix`, `ErrCheck`, `ErrRange` |

## Development

`make check` checks formatting and module metadata, vets, runs shuffled race tests, enforces 95% statement coverage and fuzzes every parser. To fuzz for longer, run `make fuzz FUZZTIME=1m`. Run `make bench` to measure.

The tests run the valid and invalid [vectors of the TypeID specification](testdata/typeid) and type-check small programs to prove that kinds do not mix. They encode every ID of the 16, 18 and 20-bit scrambler domains and decode every possible text of the 16-bit one, compare all sizes with a second implementation written from the description above, and pin sample texts so that the permutation cannot change unnoticed. Check digits are tested with published examples and with every wrong digit and swap in all numbers of up to four digits, and the Verhoeff tables are derived again from the group they represent. The module and its tests depend only on the Go standard library.

## Versioning

mark follows [semantic versioning](https://semver.org/). Minor releases before v1.0 may change the API. Changes are listed in the [changelog](CHANGELOG.md).

## Contributing

Questions, bug reports and pull requests are welcome. See the [contributing guide](https://github.com/luminyra/.github/blob/main/CONTRIBUTING.md) and [security policy](https://github.com/luminyra/.github/blob/main/SECURITY.md).

mark is released under the [MIT License](LICENSE). The TypeID vectors in `testdata/typeid` are under the [Apache License 2.0](testdata/typeid/LICENSE).
