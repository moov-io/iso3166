[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

<p align="center">
  <a href="https://pkg.go.dev/github.com/moov-io/iso3166">Package Documentation</a>
  ·
  <a href="https://slack.moov.io/">Community</a>
  ·
  <a href="https://moov.io/blog/">Blog</a>
  <br>
  <br>
</p>

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/iso3166.svg)](https://pkg.go.dev/github.com/moov-io/iso3166)
[![Build Status](https://github.com/moov-io/iso3166/workflows/Go/badge.svg)](https://github.com/moov-io/iso3166/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/iso3166)](https://goreportcard.com/report/github.com/moov-io/iso3166)
[![Repo Size](https://img.shields.io/github/languages/code-size/moov-io/iso3166?label=project%20size)](https://github.com/moov-io/iso3166)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/iso3166/master/LICENSE)
[![Slack Channel](https://img.shields.io/badge/Slack-Moov-e01563?logo=slack)](https://slack.moov.io/)
[![GitHub Stars](https://img.shields.io/github/stars/moov-io/iso3166)](https://github.com/moov-io/iso3166)
[![Twitter](https://img.shields.io/twitter/follow/moov?style=social)](https://twitter.com/moov?lang=en)

# moov-io/iso3166

The `iso3166` package looks up and validates ISO 3166-1 country codes (alpha-2, alpha-3 and numeric) and country names.

## Install

This project uses [Go Modules](https://go.dev/blog/using-go-modules) and Go 1.22 or newer. See [Golang's install instructions](https://go.dev/doc/install) for help setting up Go.

```
go get github.com/moov-io/iso3166@latest
```

To clone the repository:

```
git clone https://github.com/moov-io/iso3166.git
```

Use a [tagged release](https://github.com/moov-io/iso3166/releases/latest) in production.

## Usage

Validate an alpha-2 or alpha-3 country code, look up a code from a country name, and convert an alpha code to a numeric code.

```go
package main

import (
	"fmt"

	"github.com/moov-io/iso3166"
)

func main() {
	if iso3166.Valid("US") {
		fmt.Println("valid")
	}

	fmt.Println(iso3166.ValidAlpha2("US"))  // true
	fmt.Println(iso3166.ValidAlpha3("USA")) // true
	fmt.Println(iso3166.Valid("840"))       // false

	fmt.Println(iso3166.Alpha2("United States"))         // US
	fmt.Println(iso3166.Alpha2("Cote d'Ivoire"))         // CI
	fmt.Println(iso3166.Alpha2("United-States"))         // US
	fmt.Println(iso3166.Alpha3("Korea, Republic of"))    // KOR
	fmt.Println(iso3166.GetName("GB"))                   // United Kingdom of Great Britain and Northern Ireland
	fmt.Println(iso3166.NumericFromAlpha2("US"))         // 840
	fmt.Println(iso3166.NumericFromAlpha3("DEU"))        // 276
	fmt.Println(iso3166.FromNumeric("840"))              // US
	fmt.Println(iso3166.Alpha2ToAlpha3("US"))            // USA
	fmt.Println(iso3166.Alpha3ToAlpha2("DEU"))           // DE
	fmt.Println(len(iso3166.All()))                      // 249
}
```

`Valid`, `ValidAlpha2` and `ValidAlpha3` trim surrounding whitespace and ignore case. They accept only alpha-2 and alpha-3 codes. They do not accept numeric codes or country names.

`Alpha2` and `Alpha3` return the matching country code for a country name. They trim surrounding whitespace, collapse repeated whitespace, remove "." and "," characters, treat hyphen-minus and Unicode dashes U+2010–U+2014 as spaces, fold accents, and ignore case. Accent folding decomposes the input to Unicode NFD and removes nonspacing marks (category Mn), so `Cote d'Ivoire` and `Côte d'Ivoire` both resolve, as do `Curacao` and `Curaçao`. `United-States` resolves as `United States`. Official ISO names that `GetName` returns resolve, as do common aliases such as "United States", "England" and "UK". The misspelling "Britan" still resolves to GB for compatibility.

`GetName` returns the official ISO 3166-1 name for an alpha-2 or alpha-3 code. `NumericFromAlpha2` and `NumericFromAlpha3` return the three-digit numeric code for an alpha-2 or alpha-3 code. They trim surrounding whitespace and ignore case. They do not accept country names.

`LookupCode` is a deprecated alias for `Alpha2`. Prefer `Alpha2`.

`Alpha2ToAlpha3` and `Alpha3ToAlpha2` convert between alphabetic codes. They trim surrounding whitespace and ignore case. `All` returns every country in the table, one entry per alpha-2 code, sorted by alpha-2 code.

The table follows official ISO 3166-1 assigned codes (249 entries). It does not include user-assigned codes such as XK (Kosovo).

`Alpha2` and `Alpha3` look up only country names and aliases. They return a result for an alpha-2 code or an alpha-3 code only when that code is also an alias.

These four aliases are also ISO codes:

- "US" and "USA" are aliases for the United States of America. `Alpha2` returns `US`. `Alpha3` returns `USA`.
- "FSM" is an alias for "Micronesia, Federated States of". `Alpha2` returns `FM`. `Alpha3` returns `FSM`.
- "PNG" is an alias for Papua New Guinea. `Alpha2` returns `PG`. `Alpha3` returns `PNG`.

For each other alpha-2 code and alpha-3 code, `Alpha2` and `Alpha3` return an empty string. For example, they return an empty string for "DE", "DEU", "GB", "GBR", "FM" and "PG".

Get the alpha-2 code in this order for an alpha-2 code, an alpha-3 code, or a country name:

1. If the input is an alpha-2 code, return that code in upper case.
2. If the input is an alpha-3 code, return the alpha-2 code.
3. Return the result of `Alpha2`.

Copy this function into your program.

```go
func normalizeCountry(input string) string {
	if iso3166.ValidAlpha2(input) {
		return iso3166.Alpha3ToAlpha2(iso3166.Alpha2ToAlpha3(input))
	}
	if code := iso3166.Alpha3ToAlpha2(input); code != "" {
		return code
	}
	return iso3166.Alpha2(input)
}
```

- `normalizeCountry("DE")` returns `DE`.
- `normalizeCountry("DEU")` returns `DE`.
- `normalizeCountry(" gbr ")` returns `GB`.
- `normalizeCountry("United Kingdom")` returns `GB`.
- `normalizeCountry("USA")` returns `US`.
- `normalizeCountry("Atlantis")` returns an empty string.

`ValidAlpha2` accepts an alpha-2 code. It trims surrounding whitespace and ignores case. When the code is valid, `Alpha3ToAlpha2(Alpha2ToAlpha3(input))` returns that code in upper case. `Alpha3ToAlpha2` accepts an alpha-3 code. It trims surrounding whitespace and ignores case. If the input is not an alpha-2 code or an alpha-3 code, `Alpha2` looks up the name.

### Accepted input formats

`Alpha2` and `Alpha3` match the official names and the aliases. They use the name rules above. They do not change "St" to "Saint". They do not change "&" to "and".

`Alpha2` and `Alpha3` return an empty string for these inputs:

- "St. Lucia"
- "Trinidad & Tobago"
- "The Netherlands"
- "The Gambia"
- "Bahamas, The"
- "Republic of the Congo"
- "Hong Kong SAR"

The table has "Saint Lucia". `Alpha2` and `Alpha3` remove "." from "St. Lucia". The result is "St Lucia". The table does not have "St Lucia".

The table has "Trinidad and Tobago", "Netherlands", "Gambia", "Bahamas", "Hong Kong", "Congo" and "Republic of Congo".

`Alpha2("Congo")` returns `CG`. `Alpha3("Congo")` returns `COG`.

These names are for the Democratic Republic of the Congo. `Alpha2` returns `CD`. `Alpha3` returns `COD`.

- "Congo, Democratic Republic of the"
- "Democratic Republic of the Congo"
- "DRC"
- "DR Congo"
- "Congo Democratic Republic"

`FromNumeric` returns the alpha-2 code for a three-digit numeric country code. It trims surrounding whitespace. Then it matches the code exactly. The input must be three digits, for example "840" or "008". Each code in the table is three digits. Codes that are less than 100 start with zero.

`FromNumeric` does not add zeros. "8" does not match "008". "84" does not match "084". "0840", "840.0" and "+840" do not match a code. `FromNumeric` returns an empty string for "0840", "840.0" and "+840".

Runnable examples are in [example_test.go](example_test.go). See [CHANGELOG.md](CHANGELOG.md) for release history.

## Getting help

 channel | info
 ------- | -------
Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/iso3166/issues/new) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel to have an interactive discussion about the development of the project.

## Supported and tested platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

## Contributing

Yes please! Please review our [Contributing guide](https://github.com/moov-io/ach/blob/master/CONTRIBUTING.md) and [Code of Conduct](https://github.com/moov-io/ach/blob/master/CODE_OF_CONDUCT.md) to get started.

`make check` downloads [`lint-project.sh`](https://github.com/moov-io/infra/blob/master/go/lint-project.sh) from moov-io/infra and runs it. The script requires 60% test coverage. On Windows, `make check` skips the lint script; `go test ./...` still runs on Windows in CI.

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.
