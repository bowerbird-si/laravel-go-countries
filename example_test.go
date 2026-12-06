package countries_test

import (
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // the cookbook's time zone recipe runs on a host without zoneinfo

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	eg, err := countries.Lookup("eg")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(eg.Name(), eg.Alpha2(), eg.Alpha3(), eg.NumericCode())
	fmt.Println(eg.Capital(), eg.Currency().Code(), strings.Join(eg.Dialling().CallingCodes(), ","))
	// Output:
	// Egypt EG EGY 818
	// Cairo EGP 20
}

// The code is compared without regard to case, and an unknown code is an error.
func ExampleLookup() {
	var names []string
	for _, code := range []string{"nl", "NL", "nL"} {
		nl, _ := countries.Lookup(code)
		names = append(names, nl.Name())
	}
	fmt.Println(strings.Join(names, " "))
	_, err := countries.Lookup("nld")
	fmt.Println(err)
	// Output:
	// Netherlands Netherlands Netherlands
	// countries: unknown country code: "nld"
}

// A list of countries filters and sorts with the standard library.
func ExampleAll() {
	all := countries.All()
	fmt.Println(len(all), all[0].Alpha2(), all[len(all)-1].Alpha2())

	eu := slices.DeleteFunc(slices.Clone(all), func(c countries.Country) bool {
		return !c.Extra().EUMember().True()
	})
	slices.SortFunc(eu, func(a, b countries.Country) int { return strings.Compare(a.Name(), b.Name()) })
	fmt.Println(len(eu), eu[0].Name(), eu[1].Name())
	// Output:
	// 250 AD ZW
	// 27 Austria Belgium
}

// Where is PHP's CountryLoader::where(): a dotted path, an operator and a value, over the full
// list of every country.
func ExampleWhere() {
	african, _ := countries.Where("geo.continent", "=", map[string]any{"AF": "Africa"})
	fmt.Println("Africa:", len(african))

	members, _ := countries.Where("extra.eu_member", "==", true)
	fmt.Println("EU members:", len(members))

	shared, _ := countries.Where("dialling.calling_code", "=", []string{"1"})
	fmt.Println("Calling code 1:", shared[0].Alpha2(), shared[1].Alpha2())

	egypt, _ := countries.Where("currency.*.iso_4217_code", "=", []string{"EGP"})
	fmt.Println("Pays in EGP:", egypt[0].Name())

	large, _ := countries.Where("geo.area", ">", "12345678")
	fmt.Println("Over twelve million km²:", large[0].Alpha2(), large[1].Alpha2())
	// Output:
	// Africa: 58
	// EU members: 27
	// Calling code 1: CA US
	// Pays in EGP: Egypt
	// Over twelve million km²: AQ RU
}

// An operator PHP does not know is an error, where PHP quietly compares with =.
func ExampleWhere_unknownOperator() {
	_, err := countries.Where("capital", "LIKE", "Cairo")
	fmt.Println(err)
	// Output:
	// countries: unknown where operator: "LIKE"
}

func ExampleCurrencies() {
	eur, _ := countries.LookupCurrency("eur")
	fmt.Println(eur.Code(), eur.Name(), eur.Numeric(), eur.MinorUnit())
	fmt.Println(len(countries.Currencies()), countries.CurrencyCodes()[0])
	// Output:
	// EUR Euro 978 2
	// 156 AED
}

// Without a language code the first native name answers; with one, PHP's getters compare the code
// without regard to case and fall back to the first when it is not a native language.
func ExampleCountry_nativeNames() {
	ch, _ := countries.Lookup("ch")
	fmt.Println(ch.NativeName(), "|", ch.NativeNameIn("gsw"), "|", ch.NativeNameIn("ITA"), "|", ch.NativeNameIn("zzz"))
	for language, name := range ch.NativeNames().All() {
		fmt.Print(language, "=", name.Common(), " ")
	}
	fmt.Println()
	// Output:
	// Suisse | Schweiz | Svizzera | Suisse
	// fra=Suisse gsw=Schweiz ita=Svizzera roh=Svizra
}

func ExampleCountry_translations() {
	ch, _ := countries.Lookup("ch")
	fmt.Println(ch.TranslationIn("jpn").Common(), "|", ch.Translation().Common())

	us, _ := countries.Lookup("us")
	fmt.Println(us.TranslationIn("deu").Official())
	name, known := us.Languages().Get("eng")
	fmt.Println(us.Language(), "|", name, known)
	// Output:
	// スイス | Schweiz
	// Vereinigte Staaten von Amerika
	// English | English true
}

// Flags, boundaries and divisions are opt-in packages, so a program that never shows them stays
// small.
func ExampleCountry_flags() {
	eg, _ := countries.Lookup("eg")

	svg, _ := flags.SVG(eg.Alpha2())
	fmt.Println(strings.HasPrefix(svg, `<svg xmlns="http://www.w3.org/2000/svg"`), len(svg))

	borders, _ := geojson.Lookup(eg.Alpha2())
	var collection struct {
		Features []struct {
			Geometry struct {
				Type string `json:"type"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := json.Unmarshal(borders, &collection); err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(borders), collection.Features[0].Geometry.Type)

	governorates, _ := divisions.Lookup(eg.Alpha2())
	alexandria, _ := governorates.Get("ALX")
	fmt.Println(governorates.Len(), alexandria.Name(), len(alexandria.AltNames()))
	// Output:
	// true 16222
	// 22384 MultiPolygon
	// 27 Al Iskandariyah 6
}

// The time zone and locale lists are a snapshot of the fixtures' PHP environment. A name loads
// with the standard library as the application needs it.
func ExampleCountry_timezones() {
	us, _ := countries.Lookup("us")
	zones := us.Timezones()
	fmt.Println(zones[0], zones[len(zones)-1], slices.Contains(us.Locales(), "en_US"))
	_, err := time.LoadLocation(zones[len(zones)-1])
	fmt.Println(err)
	// Output:
	// America/Adak Pacific/Honolulu true
	// <nil>
}

// A flag with three states reports whether the data sets it. Malta is in the EU, the United
// Kingdom is recorded as not a member, and Norway's membership is not recorded at all.
func ExampleTristate() {
	for _, code := range []string{"mt", "gb", "no"} {
		c, _ := countries.Lookup(code)
		member := c.Extra().EUMember()
		fmt.Println(c.Name(), member.Known(), member.True())
	}
	// Output:
	// Malta true true
	// United Kingdom true false
	// Norway false false
}

func ExampleCountry_vatRates() {
	be, _ := countries.Lookup("be")
	rates := be.Extra().VATRates()
	fmt.Println(rates.Standard(), rates.Reduced(), rates.SuperReduced(), rates.Parking())
	fmt.Println(be.Geo().Borders(), be.Geo().Landlocked(), be.Extra().EUMember())
	// Output:
	// 21 [6 12] 0 12
	// [FRA DEU LUX NLD] false true
}

// The short list has names, codes, one calling code, one currency code and the emoji.
func ExampleShortlist() {
	for _, c := range countries.Shortlist() {
		if c.Alpha2() == "BE" {
			fmt.Println(c.Name(), c.Dialling().CallingCode(), c.Currency().Code(), c.Emoji())
		}
	}
	// Output:
	// Belgium 32 EUR 🇧🇪
}

// A country never changes. With returns a copy with one attribute set, as PHP's set() does.
func ExampleCountry_With() {
	eg, _ := countries.Lookup("eg")

	moved, err := eg.With("capital", "Alexandria")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(eg.Capital(), "|", moved.Capital())

	// Attributes that no getter covers are read by their path.
	area, _ := eg.Get("geo.area")
	fmt.Println(area)
	// Output:
	// Cairo | Alexandria
	// 1002450
}

// A country's currency, and the currencies of every country. CurrencyIn falls back to the first
// currency, as PHP's getCurrency($code) does; Currencies().Get is the exact lookup.
func ExampleCountry_currencies() {
	eg, _ := countries.Lookup("eg")
	pound := eg.Currency()
	fmt.Println(pound.Code(), pound.Name(), pound.Numeric(), pound.MinorUnit())
	fmt.Println(eg.CurrencyIn("usd").Code())
	_, ok := eg.Currencies().Get("USD")
	fmt.Println(ok)

	ssp, _ := countries.LookupCurrency("ßp")
	fmt.Println(ssp.Code(), ssp.Name())
	// Output:
	// EGP Egyptian Pound 818 2
	// EGP
	// false
	// SSP South Sudanese Pound
}

// Valid is the check of the country validation rule, for code outside a form.
func ExampleValid() {
	fmt.Println(countries.Valid("Nl"), countries.Valid("nld"), countries.Valid("../nl"))
	// Output:
	// true false false
}

// The cookbook's recipe "A country selector": the options sorted by name, each carrying its code.
func Example_countrySelector() {
	options := slices.Clone(countries.Shortlist())
	slices.SortFunc(options, func(a, b countries.Country) int { return strings.Compare(a.Name(), b.Name()) })
	for _, c := range options[:3] {
		fmt.Println(c.Alpha2(), c.Name())
	}
	// Output:
	// AF Afghanistan
	// AL Albania
	// DZ Algeria
}

// The cookbook's recipe "Time zones for a schedule": the names a country has, loaded with the
// standard library.
func Example_timeZones() {
	ch, _ := countries.Lookup("ch")
	zones := ch.Timezones()
	loc, err := time.LoadLocation(zones[0])
	if err != nil {
		fmt.Println(err)
		return
	}
	noon := time.Date(2026, time.July, 1, 12, 0, 0, 0, time.UTC)
	fmt.Println(len(zones), noon.In(loc))
	// Output:
	// 1 2026-07-01 14:00:00 +0200 CEST
}
