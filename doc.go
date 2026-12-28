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

// Package iso3166 implements lookup and validation for ISO 3166-1 country codes.
//
// Valid, ValidAlpha2 and ValidAlpha3 report whether a value is an ISO 3166-1
// alpha-2 or alpha-3 country code. They trim surrounding whitespace, remove
// U+FEFF and zero-width characters U+200B, U+200C and U+200D, and ignore case.
// They do not accept numeric country codes or country names.
//
// Alpha2 and Alpha3 return the matching country code for a country name.
// They trim surrounding whitespace, remove U+FEFF and zero-width characters
// U+200B, U+200C and U+200D, collapse repeated whitespace, remove "."
// and "," characters, treat hyphen-minus and Unicode dashes U+2010–U+2014 as
// spaces, fold accents, fold U+2018, U+2019, U+02BC, U+00B4 and backtick to
// the ASCII apostrophe, and ignore case. Accent folding decomposes the input
// to Unicode NFD and removes nonspacing marks (category Mn), so
// "Cote d'Ivoire" and "Côte d'Ivoire" both resolve, as do "Curacao" and
// "Curaçao". "United-States" resolves as "United States". Official ISO names
// that GetName returns resolve, as do common aliases such as "United States",
// "England" and "UK".
//
// GetName returns the official ISO 3166-1 name for an alpha-2 or alpha-3 code.
// NumericFromAlpha2 and NumericFromAlpha3 return the three-digit numeric code
// for an alpha-2 or alpha-3 code. They trim surrounding whitespace, remove
// U+FEFF and zero-width characters U+200B, U+200C and U+200D, and ignore case.
// They do not accept country names.
//
// LookupCode is a deprecated alias for Alpha2.
//
// FromNumeric returns the alpha-2 code for a three-digit numeric code
// (for example "840" or "008"). It trims surrounding whitespace and removes
// U+FEFF and zero-width characters U+200B, U+200C and U+200D. It requires
// a three-digit code and does not pad shorter values, so "8" does not match
// "008". Alpha2ToAlpha3 and Alpha3ToAlpha2 convert between
// alphabetic codes. All returns every country in the table, sorted by alpha-2
// code.
//
// The table follows official ISO 3166-1 assigned codes (249 entries). It does
// not include user-assigned codes such as XK (Kosovo).
package iso3166
