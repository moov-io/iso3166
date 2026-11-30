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

func TestAll(t *testing.T) {
	countries := All()
	require.Len(t, countries, 249)
	require.Equal(t, "AD", countries[0].Alpha2)
	require.Equal(t, "Andorra", countries[0].Name)
	require.Equal(t, "AND", countries[0].Alpha3)
	require.Equal(t, "020", countries[0].Numeric)
	require.Equal(t, "ZW", countries[len(countries)-1].Alpha2)

	// The returned slice is a copy.
	countries[0].Alpha2 = "XX"
	require.Equal(t, "AD", All()[0].Alpha2)

	seenNumeric := make(map[string]string, len(countries))
	for i, c := range All() {
		if i > 0 {
			require.Less(t, All()[i-1].Alpha2, c.Alpha2, c.Alpha2)
		}
		require.NotEmpty(t, c.Name, c.Alpha2)
		require.Equal(t, c.Name, GetName(c.Alpha2), c.Alpha2)
		require.Equal(t, c.Numeric, NumericFromAlpha2(c.Alpha2), c.Alpha2)
		require.Equal(t, c.Numeric, NumericFromAlpha3(c.Alpha3), c.Alpha3)
		require.Equal(t, c.Alpha3, Alpha2ToAlpha3(c.Alpha2), c.Alpha2)
		require.Equal(t, c.Alpha2, Alpha3ToAlpha2(c.Alpha3), c.Alpha3)
		require.Equal(t, c.Alpha2, FromNumeric(c.Numeric), c.Numeric)
		_, dup := seenNumeric[c.Numeric]
		require.False(t, dup, "duplicate numeric %s", c.Numeric)
		seenNumeric[c.Numeric] = c.Alpha2
	}
}

func TestFromNumeric(t *testing.T) {
	require.Equal(t, "US", FromNumeric("840"))
	require.Equal(t, "US", FromNumeric(" 840 "))
	require.Equal(t, "AL", FromNumeric("008"))
	require.Equal(t, "GB", FromNumeric("826"))
	require.Empty(t, FromNumeric("84"))
	require.Empty(t, FromNumeric("8"))
	require.Empty(t, FromNumeric(""))
	require.Empty(t, FromNumeric("999"))
	require.Empty(t, FromNumeric("US"))
}

func TestAlpha2ToAlpha3(t *testing.T) {
	require.Equal(t, "USA", Alpha2ToAlpha3("US"))
	require.Equal(t, "USA", Alpha2ToAlpha3("us"))
	require.Equal(t, "USA", Alpha2ToAlpha3(" US "))
	require.Equal(t, "GBR", Alpha2ToAlpha3("GB"))
	require.Equal(t, "DEU", Alpha2ToAlpha3("DE"))
	require.Empty(t, Alpha2ToAlpha3("USA"))
	require.Empty(t, Alpha2ToAlpha3("840"))
	require.Empty(t, Alpha2ToAlpha3(""))
	require.Empty(t, Alpha2ToAlpha3("ZZ"))
}

func TestAlpha3ToAlpha2(t *testing.T) {
	require.Equal(t, "US", Alpha3ToAlpha2("USA"))
	require.Equal(t, "US", Alpha3ToAlpha2("usa"))
	require.Equal(t, "US", Alpha3ToAlpha2(" USA "))
	require.Equal(t, "GB", Alpha3ToAlpha2("GBR"))
	require.Equal(t, "DE", Alpha3ToAlpha2("DEU"))
	require.Empty(t, Alpha3ToAlpha2("US"))
	require.Empty(t, Alpha3ToAlpha2("840"))
	require.Empty(t, Alpha3ToAlpha2(""))
	require.Empty(t, Alpha3ToAlpha2("ZZZ"))
}

func TestConversionMapsComplete(t *testing.T) {
	require.Len(t, alpha2ToAlpha3, 249)
	require.Len(t, alpha3ToAlpha2, 249)
	require.Len(t, numericToAlpha2, 249)
	for a2 := range alpha2Codes {
		require.NotEmpty(t, alpha2ToAlpha3[a2], a2)
		require.NotEmpty(t, strings.TrimSpace(NumericFromAlpha2(a2)), a2)
	}
}
