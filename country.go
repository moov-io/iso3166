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
	"slices"
	"strings"
)

// Country is one ISO 3166-1 entry.
type Country struct {
	Name    string
	Alpha2  string
	Alpha3  string
	Numeric string
}

var (
	alpha2ToAlpha3  = make(map[string]string, len(alpha2ToNumeric))
	alpha3ToAlpha2  = make(map[string]string, len(alpha3ToNumeric))
	numericToAlpha2 = make(map[string]string, len(alpha2ToNumeric))
	allCountries    []Country
)

func init() {
	for a2, num := range alpha2ToNumeric {
		numericToAlpha2[num] = a2
	}
	for a3, num := range alpha3ToNumeric {
		a2, ok := numericToAlpha2[num]
		if !ok {
			continue
		}
		alpha2ToAlpha3[a2] = a3
		alpha3ToAlpha2[a3] = a2
	}

	allCountries = make([]Country, 0, len(alpha2ToNumeric))
	for a2, num := range alpha2ToNumeric {
		allCountries = append(allCountries, Country{
			Name:    GetName(a2),
			Alpha2:  a2,
			Alpha3:  alpha2ToAlpha3[a2],
			Numeric: num,
		})
	}
	slices.SortFunc(allCountries, func(a, b Country) int {
		return strings.Compare(a.Alpha2, b.Alpha2)
	})
}

// All returns every country in the table, one entry per alpha-2 code, sorted by
// alpha-2 code.
func All() []Country {
	out := make([]Country, len(allCountries))
	copy(out, allCountries)
	return out
}

// FromNumeric returns the ISO 3166-1 alpha-2 code for a numeric country code.
//
// FromNumeric trims surrounding whitespace and removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D. Numeric codes are three digits
// (for example "840" or "008"). The function requires a three-digit code and
// does not pad shorter values, so "8" does not match "008".
func FromNumeric(numeric string) string {
	numeric = invisibleRemover.Replace(numeric)
	return numericToAlpha2[strings.TrimSpace(numeric)]
}

// Alpha2ToAlpha3 returns the ISO 3166-1 alpha-3 code for an alpha-2 code.
//
// Alpha2ToAlpha3 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case.
func Alpha2ToAlpha3(code string) string {
	return alpha2ToAlpha3[normalizeCode(code)]
}

// Alpha3ToAlpha2 returns the ISO 3166-1 alpha-2 code for an alpha-3 code.
//
// Alpha3ToAlpha2 trims surrounding whitespace, removes U+FEFF and zero-width
// characters U+200B, U+200C and U+200D, and ignores case.
func Alpha3ToAlpha2(code string) string {
	return alpha3ToAlpha2[normalizeCode(code)]
}
