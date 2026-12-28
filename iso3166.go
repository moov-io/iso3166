// Licensed to The Moov Authors under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. The Moov Authors licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package iso3166

import (
	"strings"
	"unicode"
)

// punctuationRemover removes "." and "," and replaces hyphen-minus and the
// Unicode hyphen and dash characters U+2010–U+2014 with a space.
var punctuationRemover = strings.NewReplacer(
	".", "",
	",", "",
	"-", " ",
	"‐", " ",
	"‑", " ",
	"‒", " ",
	"–", " ",
	"—", " ",
)

var (
	alpha2ByName = indexByNormalizedName(alpha2Codes)
	alpha3ByName = indexByNormalizedName(alpha3Codes)
)

func indexByNormalizedName(codes map[string][]string) map[string]string {
	out := make(map[string]string, len(codes)*2)
	for code, names := range codes {
		for _, name := range names {
			key := strings.ToUpper(normalizeName(name))
			if key == "" {
				continue
			}
			if _, exists := out[key]; !exists {
				out[key] = code
			}
		}
	}
	return out
}

// invisibleRemover deletes every UTF-8 byte order mark (U+FEFF) and every
// zero-width character U+200B, U+200C and U+200D, including characters in the
// middle of a value. Spreadsheet exports can add these characters. They are
// not whitespace, so TrimSpace does not remove them.
var invisibleRemover = strings.NewReplacer(
	"\ufeff", "",
	"\u200b", "",
	"\u200c", "",
	"\u200d", "",
)

// apostropheFolder replaces the typographic apostrophes U+2018 and U+2019,
// the modifier letter apostrophe U+02BC, the acute accent U+00B4 and the
// grave accent (backtick) with the ASCII apostrophe.
var apostropheFolder = strings.NewReplacer(
	"\u2018", "'",
	"\u2019", "'",
	"\u02bc", "'",
	"\u00b4", "'",
	"`", "'",
)

func normalizeCode(code string) string {
	code = invisibleRemover.Replace(code)
	return strings.ToUpper(strings.TrimSpace(code))
}

func normalizeName(input string) string {
	input = invisibleRemover.Replace(input)
	input = apostropheFolder.Replace(input)
	input = foldAccents(input)
	input = punctuationRemover.Replace(input)
	return strings.Join(strings.Fields(input), " ")
}

// foldAccents applies Unicode canonical decomposition (NFD) and removes
// characters in category Mn (nonspacing marks). Accented and unaccented forms
// then match, for example "Côte" and "Cote", or "Curaçao" and "Curacao".
//
// Precomposed characters are replaced with the NFD form minus nonspacing marks
// from nfdWithoutMarks (Unicode 15.1.0). Combining marks that already appear
// in the input are also removed.
func foldAccents(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for _, r := range input {
		if base, ok := nfdWithoutMarks[r]; ok {
			b.WriteString(base)
			continue
		}
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Valid returns true if code is a valid ISO 3166-1 alpha-2 or alpha-3 country code.
//
// Valid trims surrounding whitespace, removes U+FEFF and zero-width characters
// U+200B, U+200C and U+200D, and ignores case. It does not accept numeric
// country codes or country names.
//
// Example: US, USA
func Valid(code string) bool {
	return ValidAlpha2(code) || ValidAlpha3(code)
}

// ValidAlpha2 returns true if code is a valid ISO 3166-1 alpha-2 country code.
//
// ValidAlpha2 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case.
func ValidAlpha2(code string) bool {
	_, ok := alpha2Codes[normalizeCode(code)]
	return ok
}

// ValidAlpha3 returns true if code is a valid ISO 3166-1 alpha-3 country code.
//
// ValidAlpha3 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case.
func ValidAlpha3(code string) bool {
	_, ok := alpha3Codes[normalizeCode(code)]
	return ok
}

// LookupCode will attempt to find a valid ISO 3166-1-alpha-2 code for the given country name.
//
// Example: "United States" = "US"
//
// Deprecated: Use Alpha2 instead
func LookupCode(input string) string {
	return Alpha2(input)
}

// Alpha2 returns the ISO 3166-1 alpha-2 code for a country name.
//
// Alpha2 trims surrounding whitespace, removes U+FEFF and zero-width characters
// U+200B, U+200C and U+200D, collapses repeated whitespace, removes "." and ","
// characters, treats hyphen-minus and Unicode dashes U+2010–U+2014 as spaces,
// folds accents, folds U+2018, U+2019, U+02BC, U+00B4 and backtick to the ASCII
// apostrophe, and ignores case. Accent folding decomposes the input to Unicode
// NFD and removes nonspacing marks (category Mn), so "Cote d'Ivoire" and
// "Côte d'Ivoire" both resolve, as do "Curacao" and "Curaçao".
// "United-States" resolves as "United States". Official ISO names that GetName
// returns resolve, as do common aliases (for example "United States",
// "England", "UK").
//
// Example: "United States" = "US"
func Alpha2(input string) string {
	return alpha2ByName[strings.ToUpper(normalizeName(input))]
}

// Alpha3 returns the ISO 3166-1 alpha-3 code for a country name.
//
// Alpha3 uses the same name rules as Alpha2.
//
// Example: "Saudi Arabia" = "SAU"
func Alpha3(input string) string {
	return alpha3ByName[strings.ToUpper(normalizeName(input))]
}

// GetName returns the official ISO 3166-1 name for an alpha-2 or alpha-3 code.
//
// GetName trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case.
func GetName(code string) string {
	code = normalizeCode(code)
	names := alpha2Codes[code]
	if len(names) > 0 {
		return names[0]
	}

	names = alpha3Codes[code]
	if len(names) > 0 {
		return names[0]
	}

	return ""
}

// NumericFromAlpha2 returns the ISO 3166-1 numeric code for an alpha-2 code.
//
// NumericFromAlpha2 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case. It looks up alpha-2
// codes only, not country names.
func NumericFromAlpha2(input string) string {
	return alpha2ToNumeric[normalizeCode(input)]
}

// NumericFromAlpha3 returns the ISO 3166-1 numeric code for an alpha-3 code.
//
// NumericFromAlpha3 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case. It looks up alpha-3
// codes only, not country names.
func NumericFromAlpha3(input string) string {
	return alpha3ToNumeric[normalizeCode(input)]
}
