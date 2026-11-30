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

`FromNumeric` returns the alpha-2 code for a three-digit numeric country code (for example "840" or "008"). It trims surrounding whitespace. It requires a three-digit code and does not pad shorter values, so `"84"` and `"8"` do not match `"008"`. `Alpha2ToAlpha3` and `Alpha3ToAlpha2` convert between alphabetic codes. They trim surrounding whitespace and ignore case. `All` returns every country in the table, one entry per alpha-2 code, sorted by alpha-2 code.

The table follows official ISO 3166-1 assigned codes (249 entries). It does not include user-assigned codes such as XK (Kosovo).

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
