# Changelog

All notable changes to this project are documented in this file. The format
is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-23

Released as `v0.1.0`.

### Added

- `ID[K]`, a UUID with a `Kind` that is part of the Go type and of the text, such as `pay_01h455vb4pex5vsknk084sn02q`. `New` makes time-ordered IDs from version 7 UUIDs, `Parse` is strict and tells an ID of another kind (`ErrPrefix`) from malformed text (`ErrSyntax`), and `FromUUID` and `ID.UUID` convert. IDs implement the text, JSON and `database/sql` interfaces; the zero ID means no ID and is stored as NULL.
- `EncodeTypeID` and `DecodeTypeID` for TypeIDs of any prefix, tested against the vectors of the TypeID specification 0.3.0.
- `CodeFormat`, random codes in Crockford's base 32 with a chosen number of symbols, optional groups and an optional check symbol. `CodeFormat.Parse` ignores case, hyphens and spaces and takes I and L for 1 and O for 0.
- `Scrambler`, a keyed permutation of int64 IDs over a domain of 16 to 64 bits with fixed-length texts, so that public IDs reveal neither counts nor order.
- `WithLuhn`, `VerifyLuhn`, `WithVerhoeff` and `VerifyVerhoeff` compute and verify check digits.
