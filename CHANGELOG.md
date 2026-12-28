## v0.6.1 (Released 2026-12-22)

BUG FIXES

- Remove the incorrect comma from the country names of Saint Martin (French part) and Sint Maarten (Dutch part) (#35)

BUILD

- Update the GitHub Actions workflow dependencies (#32, #33, #34)

## v0.6.0 (Released 2026-12-02)

IMPROVEMENTS

- Fold accents (Unicode NFD, strip category Mn) and treat hyphens as spaces in `Alpha2` and `Alpha3` name lookup

BUILD

- Update the Go dependencies to their latest versions

## v0.5.0 (Released 2026-11-30)

IMPROVEMENTS

- Add `All`, `FromNumeric`, `Alpha2ToAlpha3` and `Alpha3ToAlpha2`

BUG FIXES

- Restore `NumericFromAlpha2` and `NumericFromAlpha3` so they look up alpha codes, not country names
- Resolve official ISO names that contain commas in `Alpha2` and `Alpha3`
- Trim surrounding whitespace in `Valid`, `ValidAlpha2`, `ValidAlpha3` and `GetName`. Collapse repeated whitespace in name lookup
- Correct the GB alias typo to "Britain" (keep "Britan" for compatibility) and add "UK"
- Add short aliases for Bolivia and Sint Maarten

DOCUMENTATION

- Fix the Slack badge and point the GoDoc badge to pkg.go.dev
- Add install and usage examples for the full API
- Add a package comment, Example functions and this changelog
- Record the required Go version (1.22 or newer) and the `make check` lint script
- Correct copied doc comments on `ValidAlpha2`, `ValidAlpha3`, `Alpha2` and `Alpha3`

## v0.4.0 (Released 2026-01-23)

IMPROVEMENTS

- Add ISO 3166-1 numeric codes, `NumericFromAlpha2` and `NumericFromAlpha3`

## v0.3.0 (Released 2025-08-01)

IMPROVEMENTS

- Add ISO 3166-1 alpha-3 codes, `ValidAlpha2`, `ValidAlpha3`, `Alpha2` and `Alpha3`
- Deprecate `LookupCode` in favor of `Alpha2`

## v0.2.1 (Released 2025-02-13)

BUG FIXES

- Remove "." and "," characters in `LookupCode` before name matching

## v0.2.0 (Released 2025-02-13)

IMPROVEMENTS

- Add `GetName`
- Add more common country names and abbreviations

## v0.1.1 (Released 2025-01-23)

BUILD

- Lower the required Go version

## v0.1.0 (Released 2025-01-23)

This is the initial release of `iso3166`, extracted from moov-io/ach internal packages.

The complete release history is also on [GitHub Releases](https://github.com/moov-io/iso3166/releases).
