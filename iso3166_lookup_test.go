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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNumericFromAlpha2(t *testing.T) {
	require.Equal(t, "840", NumericFromAlpha2("US"))
	require.Equal(t, "840", NumericFromAlpha2("us"))
	require.Equal(t, "840", NumericFromAlpha2(" US "))
	require.Equal(t, "276", NumericFromAlpha2("DE"))
	require.Equal(t, "826", NumericFromAlpha2("GB"))
	require.Equal(t, "410", NumericFromAlpha2("KR"))
	require.Empty(t, NumericFromAlpha2("United States"))
	require.Empty(t, NumericFromAlpha2("USA"))
	require.Empty(t, NumericFromAlpha2(""))
	require.Empty(t, NumericFromAlpha2("ZZ"))

	for code, numeric := range alpha2ToNumeric {
		require.Equal(t, numeric, NumericFromAlpha2(code), code)
		require.Equal(t, numeric, NumericFromAlpha2(strings.ToLower(code)), code)
	}
	require.Len(t, alpha2ToNumeric, 249)
}

func TestNumericFromAlpha3(t *testing.T) {
	require.Equal(t, "840", NumericFromAlpha3("USA"))
	require.Equal(t, "840", NumericFromAlpha3("usa"))
	require.Equal(t, "840", NumericFromAlpha3(" USA "))
	require.Equal(t, "276", NumericFromAlpha3("DEU"))
	require.Equal(t, "826", NumericFromAlpha3("GBR"))
	require.Empty(t, NumericFromAlpha3("United States"))
	require.Empty(t, NumericFromAlpha3("US"))
	require.Empty(t, NumericFromAlpha3(""))
	require.Empty(t, NumericFromAlpha3("ZZZ"))

	for code, numeric := range alpha3ToNumeric {
		require.Equal(t, numeric, NumericFromAlpha3(code), code)
		require.Equal(t, numeric, NumericFromAlpha3(strings.ToLower(code)), code)
	}
	require.Len(t, alpha3ToNumeric, 249)
}

func TestGetNameAlpha2RoundTrip(t *testing.T) {
	require.Len(t, alpha2Codes, 249)
	for code := range alpha2Codes {
		name := GetName(code)
		require.NotEmpty(t, name, code)
		require.Equal(t, code, Alpha2(name), "Alpha2(GetName(%q)) name=%q", code, name)
		require.Equal(t, code, Alpha2(strings.ToLower(name)), code)

		unaccented := foldAccents(name)
		require.Equal(t, code, Alpha2(unaccented), "Alpha2(foldAccents(GetName(%q))) name=%q unaccented=%q", code, name, unaccented)

		hyphenated := strings.ReplaceAll(name, " ", "-")
		require.Equal(t, code, Alpha2(hyphenated), "Alpha2(hyphenated GetName(%q)) name=%q", code, hyphenated)
	}
}

func TestGetNameAlpha3RoundTrip(t *testing.T) {
	require.Len(t, alpha3Codes, 249)
	for code := range alpha3Codes {
		name := GetName(code)
		require.NotEmpty(t, name, code)
		require.Equal(t, code, Alpha3(name), "Alpha3(GetName(%q)) name=%q", code, name)
		require.Equal(t, code, Alpha3(strings.ToLower(name)), code)
		require.Equal(t, code, Alpha3(foldAccents(name)), code)
		require.Equal(t, code, Alpha3(strings.ReplaceAll(name, " ", "-")), code)
	}
}

func TestAlpha2NameAliases(t *testing.T) {
	cases := map[string]string{
		"Bolivia":                         "BO",
		"bolivia, plurinational state of": "BO",
		"Britain":                         "GB",
		"Britan":                          "GB",
		"UK":                              "GB",
		"uk":                              "GB",
		"England":                         "GB",
		"Sint Maarten":                    "SX",
		"South Korea":                     "KR",
		"Korea, Republic of":              "KR",
		"  united   states  ":             "US",
		"U.S.A":                           "US",
		"U.S.,  Virgin Islands":           "VI",
		"Aland Islands":                   "AX",
	}
	for input, want := range cases {
		require.Equal(t, want, Alpha2(input), input)
	}
	require.Equal(t, "BOL", Alpha3("Bolivia"))
	require.Equal(t, "GBR", Alpha3("UK"))
	require.Equal(t, "GBR", Alpha3("Britain"))
	require.Equal(t, "GBR", Alpha3("Britan"))
	require.Equal(t, "ALA", Alpha3("Aland Islands"))
	require.Equal(t, "IRL", Alpha3("Eire"))
	require.Equal(t, "LKA", Alpha3("Ceylon"))
}

func TestSaintMartinAndSintMaartenNames(t *testing.T) {
	cases := []struct {
		alpha2, alpha3, name string
	}{
		{"MF", "MAF", "Saint Martin (French part)"},
		{"SX", "SXM", "Sint Maarten (Dutch part)"},
	}
	for _, tc := range cases {
		require.Equal(t, tc.name, GetName(tc.alpha2))
		require.Equal(t, tc.name, GetName(tc.alpha3))

		var listed []Country
		for _, c := range All() {
			if c.Alpha2 == tc.alpha2 {
				listed = append(listed, c)
			}
		}
		require.Equal(t, []Country{{Name: tc.name, Alpha2: tc.alpha2, Alpha3: tc.alpha3, Numeric: NumericFromAlpha2(tc.alpha2)}}, listed)

		require.Equal(t, tc.alpha2, Alpha2(tc.name))
		require.Equal(t, tc.alpha3, Alpha3(tc.name))
		withComma := strings.Replace(tc.name, " (", ", (", 1)
		require.Equal(t, tc.alpha2, Alpha2(withComma))
		require.Equal(t, tc.alpha3, Alpha3(withComma))
	}
}

func TestFoldAccents(t *testing.T) {
	require.Equal(t, "Cote d'Ivoire", foldAccents("Côte d'Ivoire"))
	require.Equal(t, "Cote d'Ivoire", foldAccents("Cote d'Ivoire"))
	require.Equal(t, "Curacao", foldAccents("Curaçao"))
	require.Equal(t, "Aland Islands", foldAccents("Åland Islands"))
	require.Equal(t, "Turkiye", foldAccents("Türkiye"))
	// Already-decomposed input (o + combining circumflex).
	require.Equal(t, "Cote", foldAccents("Côte"))
}

func TestAlpha2AccentAndHyphenNormalization(t *testing.T) {
	cases := map[string]string{
		"Cote d'Ivoire":    "CI",
		"Côte d'Ivoire":    "CI",
		"Ivory Coast":      "CI",
		"Curacao":          "CW",
		"Curaçao":          "CW",
		"Aland Islands":    "AX",
		"Åland Islands":    "AX",
		"Saint Barthelemy": "BL",
		"Saint Barthélemy": "BL",
		"Reunion":          "RE",
		"Réunion":          "RE",
		"Turkiye":          "TR",
		"Türkiye":          "TR",
		"United-States":    "US",
		"united-states":    "US",
		"Guinea-Bissau":    "GW",
		"Timor-Leste":      "TL",
		"Timor Leste":      "TL",
	}
	for input, want := range cases {
		require.Equal(t, want, Alpha2(input), input)
		require.Equal(t, Alpha2ToAlpha3(want), Alpha3(input), input)
	}
}

func TestValidWhitespace(t *testing.T) {
	require.True(t, Valid(" US"))
	require.True(t, Valid("US "))
	require.True(t, Valid(" us "))
	require.True(t, Valid(" USA "))
	require.True(t, ValidAlpha2(" US "))
	require.True(t, ValidAlpha3(" USA "))
	require.False(t, Valid("840"))
	require.False(t, Valid(" 840 "))
	require.False(t, Valid("United States"))
	require.False(t, ValidAlpha2("USA"))
	require.False(t, ValidAlpha3("US"))
}

func TestAlpha2TypographicApostrophes(t *testing.T) {
	cases := map[string]string{
		"Cote d\u2019Ivoire":                          "CI",
		"Cote d\u2018Ivoire":                          "CI",
		"C\u00f4te d'Ivoire":                          "CI",
		"C\u00f4te d\u2019Ivoire":                     "CI",
		"C\u00f4te d\u2018Ivoire":                     "CI",
		"Cote d\u02bcIvoire":                          "CI",
		"Cote d\u00b4Ivoire":                          "CI",
		"Cote d`Ivoire":                               "CI",
		"\ufeffCote d\u2019Ivoire":                    "CI",
		"Korea, Democratic People\u2019s Republic of": "KP",
		"Lao People\u2019s Democratic Republic":       "LA",
	}
	for input, want := range cases {
		require.Equal(t, want, Alpha2(input), "%q", input)
		require.Equal(t, Alpha2ToAlpha3(want), Alpha3(input), "%q", input)
	}
}

func TestInvisibleCharacters(t *testing.T) {
	for _, r := range []string{"\ufeff", "\u200b", "\u200c", "\u200d"} {
		require.True(t, Valid(r+"US"), "%q", r)
		require.True(t, Valid("US"+r), "%q", r)
		require.True(t, ValidAlpha2(" "+r+"us "), "%q", r)
		require.True(t, ValidAlpha3(r+"USA"), "%q", r)
		require.Equal(t, "DE", Alpha2(r+"Germany"), "%q", r)
		require.Equal(t, "DEU", Alpha3("Germany"+r), "%q", r)
		require.Equal(t, "United States of America", GetName(r+"US"), "%q", r)
		require.Equal(t, "840", NumericFromAlpha2("US"+r), "%q", r)
		require.Equal(t, "276", NumericFromAlpha3(r+"DEU"), "%q", r)
		require.Equal(t, "USA", Alpha2ToAlpha3(r+"US"), "%q", r)
		require.Equal(t, "DE", Alpha3ToAlpha2("DEU"+r), "%q", r)
		// FromNumeric removes the same characters, then matches a three-digit code.
		require.Equal(t, "US", FromNumeric(r+"840"), "%q", r)
		require.Equal(t, "US", FromNumeric("840"+r), "%q", r)
		require.Equal(t, "US", FromNumeric("8"+r+"40"), "%q", r)
	}
	// Removal applies in the middle of a code or a name, not only at the ends.
	require.True(t, Valid("U\u200bS"))
	require.True(t, ValidAlpha3("US\u200dA"))
	require.Equal(t, "DE", Alpha2("Ger\u200bmany"))
	// Invisible characters do not make an invalid value valid, and they do not
	// turn a code into a name lookup.
	require.False(t, Valid("\ufeff"))
	require.False(t, Valid("\u200b840"))
	require.Empty(t, Alpha2("\ufeffDE"))
	require.Empty(t, Alpha3("\ufeffDEU"))
	require.Empty(t, FromNumeric("\ufeff84"))
	require.Empty(t, FromNumeric("0840"))
	require.Empty(t, FromNumeric("840.0"))
	require.Empty(t, FromNumeric("+840"))
	require.Equal(t, "US", FromNumeric("840"))
	require.Equal(t, "US", FromNumeric(" 840 "))
	require.Equal(t, "AL", FromNumeric("008"))
}
