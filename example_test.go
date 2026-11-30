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

package iso3166_test

import (
	"fmt"

	"github.com/moov-io/iso3166"
)

func ExampleValid() {
	fmt.Println(iso3166.Valid("US"))
	fmt.Println(iso3166.Valid(" usa "))
	fmt.Println(iso3166.Valid("840"))
	fmt.Println(iso3166.Valid("United States"))
	// Output:
	// true
	// true
	// false
	// false
}

func ExampleAlpha2() {
	fmt.Println(iso3166.Alpha2("United States"))
	fmt.Println(iso3166.Alpha2("Cote d'Ivoire"))
	fmt.Println(iso3166.Alpha2("United-States"))
	fmt.Println(iso3166.Alpha2("UK"))
	// Output:
	// US
	// CI
	// US
	// GB
}

func ExampleAlpha3() {
	fmt.Println(iso3166.Alpha3("United States"))
	fmt.Println(iso3166.Alpha3("Bolivia"))
	// Output:
	// USA
	// BOL
}

func ExampleGetName() {
	fmt.Println(iso3166.GetName("US"))
	fmt.Println(iso3166.GetName("gbr"))
	// Output:
	// United States of America
	// United Kingdom of Great Britain and Northern Ireland
}

func ExampleNumericFromAlpha2() {
	fmt.Println(iso3166.NumericFromAlpha2("US"))
	fmt.Println(iso3166.NumericFromAlpha2(" de "))
	fmt.Println(iso3166.NumericFromAlpha2("United States"))
	// Output:
	// 840
	// 276
	//
}

func ExampleFromNumeric() {
	fmt.Println(iso3166.FromNumeric("840"))
	fmt.Println(iso3166.FromNumeric("008"))
	fmt.Println(iso3166.Alpha2ToAlpha3("US"))
	fmt.Println(iso3166.Alpha3ToAlpha2("DEU"))
	// Output:
	// US
	// AL
	// USA
	// DE
}

func ExampleAll() {
	countries := iso3166.All()
	fmt.Println(countries[0].Alpha2, countries[0].Alpha3, countries[0].Numeric, len(countries))
	// Output: AD AND 020 249
}
