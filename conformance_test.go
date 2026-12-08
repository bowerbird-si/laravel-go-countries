package countries_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

// The shared PHP fixtures live in testdata/conformance, copied from their owner by
// scripts/kit parity sync. PHP is the oracle: every case here compares the package's answer with
// what the pinned PHP package produced, and a failure names the case's id.

const fixturesDir = "testdata/conformance"

func fixtureObject(t *testing.T, name string) *attr.Object {
	t.Helper()
	return fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, fixturesDir, name)))
}

// section returns the cases of one section of a fixture object.
func section(t *testing.T, doc *attr.Object, key string) []*attr.Object {
	t.Helper()
	list, ok := fixtures.Get(doc, key).([]any)
	if !ok {
		t.Fatalf("the fixture has no %q list", key)
	}
	out := make([]*attr.Object, len(list))
	for i, item := range list {
		out[i] = fixtures.Object(t, item)
	}
	return out
}

// cases returns the {id, value} cases of a fixture.
func cases(t *testing.T, name string) []*attr.Object {
	t.Helper()
	return section(t, fixtureObject(t, name), "cases")
}

func text(v any) string {
	s, _ := v.(string)
	return s
}

func byCode(list []countries.Country) map[string]countries.Country {
	out := make(map[string]countries.Country, len(list))
	for _, c := range list {
		out[strings.ToLower(c.Alpha2())] = c
	}
	return out
}

func lowerCodes(list []countries.Country) []string {
	out := make([]string, len(list))
	for i, c := range list {
		out[i] = strings.ToLower(c.Alpha2())
	}
	return out
}

// sha256Hex is how the fixtures carry whole files.
func sha256Hex(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func TestConformanceManifest(t *testing.T) {
	manifest := fixtureObject(t, "manifest.json")
	if got := fixtures.Get(manifest, "format_version"); got != int64(2) {
		t.Fatalf("the fixtures are format version %v; this runner reads version 2", got)
	}
	count := fixtures.CaseCount(t, fixturesDir)
	if want := fixtures.Get(manifest, "cases"); int64(count) != want {
		t.Errorf("the fixtures hold %d cases by the owner's counting rule; manifest.json says %v", count, want)
	}
	parity, err := os.ReadFile("parity.toml")
	if err != nil {
		t.Fatal(err)
	}
	declared := regexp.MustCompile(`(?m)^count = (\d+)$`).FindStringSubmatch(string(parity))
	if declared == nil || declared[1] != strconv.Itoa(count) {
		t.Errorf("parity.toml's [fixtures] count is %v; the fixtures hold %d cases", declared, count)
	}
}

// shortlist.jsonl, longlist.jsonl and country_file.jsonl are the three country lists as PHP
// decoded them.
func TestConformanceLists(t *testing.T) {
	for _, source := range []struct {
		file string
		list map[string]countries.Country
	}{
		{"longlist.jsonl", byCode(countries.All())},
		{"shortlist.jsonl", byCode(countries.Shortlist())},
	} {
		for _, line := range fixtures.Lines(t, fixturesDir, source.file) {
			row := fixtures.Object(t, fixtures.Tree(t, line))
			id, code := text(fixtures.Get(row, "id")), text(fixtures.Get(row, "code"))
			t.Run(id, func(t *testing.T) {
				data, err := json.Marshal(source.list[code])
				if err != nil {
					t.Fatal(err)
				}
				fixtures.Equal(t, fixtures.Tree(t, data), fixtures.Get(row, "attributes"), "attributes")
			})
		}
	}
	for _, line := range fixtures.Lines(t, fixturesDir, "country_file.jsonl") {
		row := fixtures.Object(t, fixtures.Tree(t, line))
		id, code := text(fixtures.Get(row, "id")), text(fixtures.Get(row, "code"))
		t.Run(id, func(t *testing.T) {
			c, err := countries.Lookup(code)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			fixtures.Equal(t, fixtures.Tree(t, data), fixtures.Get(row, "attributes"), "attributes")
		})
	}
}

// getterCalls is every no-argument getter of PHP's Country, as the Go port answers it.
var getterCalls = map[string]func(c countries.Country) any{
	"getName":                           func(c countries.Country) any { return c.Name() },
	"getOfficialName":                   func(c countries.Country) any { return c.OfficialName() },
	"getNativeName":                     func(c countries.Country) any { return c.NativeName() },
	"getNativeOfficialName":             func(c countries.Country) any { return c.NativeOfficialName() },
	"getNativeNames":                    func(c countries.Country) any { return c.NativeNames() },
	"getDemonym":                        func(c countries.Country) any { return c.Demonym() },
	"getCapital":                        func(c countries.Country) any { return c.Capital() },
	"getIsoAlpha2":                      func(c countries.Country) any { return c.Alpha2() },
	"getIsoAlpha3":                      func(c countries.Country) any { return c.Alpha3() },
	"getIsoNumeric":                     func(c countries.Country) any { return c.NumericCode() },
	"getCurrency":                       func(c countries.Country) any { return c.Currency() },
	"getCurrencies":                     func(c countries.Country) any { return c.Currencies() },
	"getTld":                            func(c countries.Country) any { return c.TLD() },
	"getTlds":                           func(c countries.Country) any { return c.TLDs() },
	"getAltSpellings":                   func(c countries.Country) any { return c.AltSpellings() },
	"getLanguage":                       func(c countries.Country) any { return c.Language() },
	"getLanguages":                      func(c countries.Country) any { return c.Languages() },
	"getTranslations":                   func(c countries.Country) any { return c.Translations() },
	"getTranslation":                    func(c countries.Country) any { return c.Translation() },
	"getGeodata":                        func(c countries.Country) any { v, _ := c.Get("geo"); return v },
	"getContinent":                      func(c countries.Country) any { return c.Geo().Continent() },
	"usesPostalCode":                    func(c countries.Country) any { return c.Geo().UsesPostalCode() },
	"getLatitude":                       func(c countries.Country) any { return c.Geo().Latitude() },
	"getLongitude":                      func(c countries.Country) any { return c.Geo().Longitude() },
	"getLatitudeDesc":                   func(c countries.Country) any { return c.Geo().LatitudeDesc() },
	"getLongitudeDesc":                  func(c countries.Country) any { return c.Geo().LongitudeDesc() },
	"getMaxLatitude":                    func(c countries.Country) any { return c.Geo().MaxLatitude() },
	"getMaxLongitude":                   func(c countries.Country) any { return c.Geo().MaxLongitude() },
	"getMinLatitude":                    func(c countries.Country) any { return c.Geo().MinLatitude() },
	"getMinLongitude":                   func(c countries.Country) any { return c.Geo().MinLongitude() },
	"getArea":                           func(c countries.Country) any { return c.Geo().Area() },
	"getRegion":                         func(c countries.Country) any { return c.Geo().Region() },
	"getSubregion":                      func(c countries.Country) any { return c.Geo().Subregion() },
	"getWorldRegion":                    func(c countries.Country) any { return c.Geo().WorldRegion() },
	"getRegionCode":                     func(c countries.Country) any { return c.Geo().RegionCode() },
	"getSubregionCode":                  func(c countries.Country) any { return c.Geo().SubregionCode() },
	"isLandlocked":                      func(c countries.Country) any { return c.Geo().Landlocked() },
	"getBorders":                        func(c countries.Country) any { return c.Geo().Borders() },
	"isIndependent":                     func(c countries.Country) any { return c.Geo().Independence() },
	"getCallingCode":                    func(c countries.Country) any { return c.Dialling().CallingCode() },
	"getCallingCodes":                   func(c countries.Country) any { return c.Dialling().CallingCodes() },
	"getNationalPrefix":                 func(c countries.Country) any { return c.Dialling().NationalPrefix() },
	"getNationalNumberLength":           func(c countries.Country) any { return c.Dialling().NationalNumberLength() },
	"getNationalNumberLengths":          func(c countries.Country) any { return c.Dialling().NationalNumberLengths() },
	"getNationalDestinationCodeLength":  func(c countries.Country) any { return c.Dialling().NationalDestinationCodeLength() },
	"getnationaldestinationcodelengths": func(c countries.Country) any { return c.Dialling().NationalDestinationCodeLengths() },
	"getInternationalPrefix":            func(c countries.Country) any { return c.Dialling().InternationalPrefix() },
	"getExtra":                          func(c countries.Country) any { v, _ := c.Get("extra"); return v },
	"getGeonameid":                      func(c countries.Country) any { return c.Extra().GeonameID() },
	"getEdgar":                          func(c countries.Country) any { return c.Extra().EDGAR() },
	"getItu":                            func(c countries.Country) any { return c.Extra().ITU() },
	"getMarc":                           func(c countries.Country) any { return c.Extra().MARC() },
	"getWmo":                            func(c countries.Country) any { return c.Extra().WMO() },
	"getDs":                             func(c countries.Country) any { return c.Extra().DS() },
	"getFifa":                           func(c countries.Country) any { return c.Extra().FIFA() },
	"getFips":                           func(c countries.Country) any { return c.Extra().FIPS() },
	"getGaul":                           func(c countries.Country) any { return c.Extra().GAUL() },
	"getIoc":                            func(c countries.Country) any { return c.Extra().IOC() },
	"getCowc":                           func(c countries.Country) any { return c.Extra().COWC() },
	"getCown":                           func(c countries.Country) any { return c.Extra().COWN() },
	"getFao":                            func(c countries.Country) any { return c.Extra().FAO() },
	"getImf":                            func(c countries.Country) any { return c.Extra().IMF() },
	"getAr5":                            func(c countries.Country) any { return c.Extra().AR5() },
	"getAddressFormat":                  func(c countries.Country) any { return c.Extra().AddressFormat() },
	"isEuMember":                        func(c countries.Country) any { return c.Extra().EUMember() },
	"getDataProtection":                 func(c countries.Country) any { return c.Extra().DataProtection() },
	"getVatRates":                       func(c countries.Country) any { return c.Extra().VATRates() },
	"getEmoji":                          func(c countries.Country) any { return c.Emoji() },
	"getTimezones":                      func(c countries.Country) any { return c.Timezones() },
	"getLocales":                        func(c countries.Country) any { return c.Locales() },
}

// The PHP getters that declare a string or a number: PHP's null for one of them is the port's zero
// value of that type.
var (
	stringGetters = map[string]bool{}
	numberGetters = map[string]bool{}
)

// phpErrorKeys are the getters that throw a TypeError on the shipped data, with the attribute each
// reads: the data holds the integer 0 where PHP declares a string, or null where PHP calls current().
// The port answers the zero value of the getter's type, which the diverged rows
// countries.country.get_zero_valued_codes and countries.country.get_missing_dialling_lengths record.
var phpErrorKeys = map[string]string{
	"getEdgar":                         "extra.edgar",
	"getItu":                           "extra.itu",
	"getFifa":                          "extra.fifa",
	"getMarc":                          "extra.marc",
	"getInternationalPrefix":           "dialling.international_prefix",
	"getNationalNumberLength":          "dialling.national_number_lengths",
	"getNationalDestinationCodeLength": "dialling.national_destination_code_lengths",
}

func init() {
	for _, name := range []string{
		"getName", "getOfficialName", "getNativeName", "getNativeOfficialName", "getDemonym", "getCapital", "getIsoAlpha2",
		"getIsoAlpha3", "getIsoNumeric", "getTld", "getLanguage", "getContinent", "getLatitude", "getLongitude", "getLatitudeDesc",
		"getLongitudeDesc", "getMaxLatitude", "getMaxLongitude", "getMinLatitude", "getMinLongitude", "getRegion", "getSubregion",
		"getWorldRegion", "getRegionCode", "getSubregionCode", "isIndependent", "getCallingCode", "getNationalPrefix",
		"getInternationalPrefix", "getEdgar", "getItu", "getMarc", "getWmo", "getDs", "getFifa", "getFips", "getIoc", "getCowc",
		"getAr5", "getAddressFormat", "getDataProtection", "getEmoji",
	} {
		stringGetters[name] = true
	}
	for _, name := range []string{"getArea", "getNationalNumberLength", "getNationalDestinationCodeLength", "getGeonameid", "getGaul", "getCown", "getFao", "getImf"} {
		numberGetters[name] = true
	}
}

// getterAnswer is what the port returns for one PHP getter on one country.
func getterAnswer(t *testing.T, name string, c countries.Country) any {
	t.Helper()
	if call, ok := getterCalls[name]; ok {
		return call(c)
	}
	code := strings.ToLower(c.Alpha2())
	switch name {
	case "getFlag":
		data, err := flags.SVG(code)
		if err != nil {
			t.Fatalf("flags.SVG(%q): %v", code, err)
		}
		return map[string]any{"sha256": sha256Hex([]byte(data)), "bytes": len(data)}
	case "getGeoJson":
		data, err := geojson.Lookup(code)
		if err != nil {
			t.Fatalf("geojson.Lookup(%q): %v", code, err)
		}
		return map[string]any{"sha256": sha256Hex(data), "bytes": len(data)}
	case "getDivisions":
		set, err := divisions.Lookup(code)
		if err != nil {
			t.Fatalf("divisions.Lookup(%q): %v", code, err)
		}
		return set
	}
	t.Fatalf("no Go answer for the PHP getter %s: add it to getterCalls", name)
	return nil
}

// getterExpect is what the port must answer for the outcome PHP recorded: PHP's value as it is, or
// the answer of a diverged row of parity.toml where PHP threw a TypeError. A PHP error of another
// class, and one that no row records, fails the test.
func getterExpect(t *testing.T, name string, res *attr.Object, c countries.Country) any {
	t.Helper()
	value := fixtures.Get(res, "value")
	if fixtures.Get(res, "ok") != true {
		phpThrewTypeError(t, name, res)
		return phpThrewExpect(t, name, c)
	}
	switch {
	case name == "getFlag", name == "getGeoJson":
		// The sweep carries each whole file as a digest and a length.
		digest := attr.New()
		digest.Set("sha256", fixtures.Get(res, "sha256"))
		digest.Set("bytes", fixtures.Get(res, "bytes"))
		return digest
	case stringGetters[name] && value == nil:
		return "" // PHP's null
	case name == "getDataProtection" && value == false:
		return "" // the false in the Maldives' own record (countries.country.get_data_protection_false)
	case numberGetters[name] && value == nil:
		return int64(0) // PHP's null for a country without such a length
	}
	return value
}

// phpThrewTypeError fails the test unless PHP recorded a TypeError. The diverged rows answer for
// that class alone, so another error is not accepted as one of them.
func phpThrewTypeError(t *testing.T, id string, result *attr.Object) {
	t.Helper()
	phpThrewClass(t, id, result, "TypeError")
}

// phpThrewClass fails the test unless PHP recorded an error of the class.
func phpThrewClass(t *testing.T, id string, result *attr.Object, class string) {
	t.Helper()
	if got := fixtures.Get(result, "error"); got != class {
		t.Fatalf("PHP threw %s from %s (%s); the diverged rows answer for a %s only", got, id, fixtures.Get(result, "message"), class)
	}
}

// phpThrewExpect is the port's answer where PHP threw a TypeError. Each one is tied to the diverged
// row that records it and to the value in the record that made PHP throw, so an error of another
// kind is not accepted.
func phpThrewExpect(t *testing.T, name string, c countries.Country) any {
	t.Helper()
	switch name {
	case "getArea":
		// countries.country.get_area_fraction: PHP declares an int and the record holds a fraction.
		area, isFraction := valueOf(c, "geo.area").(float64)
		if !isFraction {
			t.Fatalf("PHP's getArea() threw, but geo.area holds %s, not a fraction", fixtures.Show(valueOf(c, "geo.area")))
		}
		return area
	case "getCurrency", "getCurrencies", "getCallingCode":
		// countries.loader.countries_shortlist_hydrated: the short list keeps the calling code and the
		// currency as scalars, which PHP passes to current(). The port answers with the code alone.
		key := "currency"
		if name == "getCallingCode" {
			key = "calling_code"
		}
		scalar, isString := valueOf(c, key).(string)
		if _, isFalse := valueOf(c, key).(bool); !isString && !isFalse {
			t.Fatalf("PHP's %s() threw, but %s holds %s, not a scalar", name, key, fixtures.Show(valueOf(c, key)))
		}
		switch name {
		case "getCurrency":
			if isString {
				return codeOnly(scalar)
			}
		case "getCurrencies":
			if isString {
				out := attr.New()
				out.Set(scalar, codeOnly(scalar))
				return out
			}
		case "getCallingCode":
			return scalar
		}
		return nil
	}
	key, recorded := phpErrorKeys[name]
	if !recorded {
		t.Fatalf("PHP threw from %s() on %s, and no diverged row of parity.toml records it", name, c.Alpha2())
	}
	raw := valueOf(c, key)
	if _, isString := raw.(string); isString || (raw == nil && !numberGetters[name]) {
		t.Fatalf("PHP threw from %s(), but %s holds %s", name, key, fixtures.Show(raw))
	}
	if numberGetters[name] {
		return int64(0) // countries.country.get_missing_dialling_lengths: XK's null lengths
	}
	return "" // countries.country.get_zero_valued_codes: the integer 0 in place of a code
}

// codeOnly is a currency record that names the code alone: what the port returns for the short
// list's scalar, where PHP throws.
func codeOnly(code string) *attr.Object {
	out := attr.New()
	out.Set("iso_4217_code", code)
	return out
}

func valueOf(c countries.Country, key string) any {
	v, _ := c.Get(key)
	return v
}

func TestConformanceGetters(t *testing.T) {
	for _, source := range []struct {
		file      string
		countries map[string]countries.Country
	}{
		{"getters_country.jsonl", lookedUp(t)},
		{"getters_longlist.jsonl", byCode(countries.All())},
		{"getters_shortlist.jsonl", byCode(countries.Shortlist())},
	} {
		for _, line := range fixtures.Lines(t, fixturesDir, source.file) {
			row := fixtures.Object(t, fixtures.Tree(t, line))
			id, code := text(fixtures.Get(row, "id")), text(fixtures.Get(row, "code"))
			t.Run(id, func(t *testing.T) {
				c := source.countries[code]
				getters := fixtures.Object(t, fixtures.Get(row, "getters"))
				if getters.Len() != len(getterCalls)+3 {
					t.Errorf("the sweep has %d getters; this runner knows %d", getters.Len(), len(getterCalls)+3)
				}
				attr.Each(getters, func(name string, result any) bool {
					want := getterExpect(t, name, fixtures.Object(t, result), c)
					fixtures.Equal(t, fixtures.JSON(t, getterAnswer(t, name, c)), want, name)
					return true
				})
			})
		}
	}
}

func lookedUp(t *testing.T) map[string]countries.Country {
	t.Helper()
	out := map[string]countries.Country{}
	for _, code := range fixtureCodes(t, "country_file.jsonl") {
		c, err := countries.Lookup(code)
		if err != nil {
			t.Fatal(err)
		}
		out[strings.ToLower(code)] = c
	}
	return out
}

// fixtureCodes returns the codes of a country list fixture.
func fixtureCodes(t *testing.T, file string) []string {
	t.Helper()
	var out []string
	for _, line := range fixtures.Lines(t, fixturesDir, file) {
		out = append(out, text(fixtures.Get(fixtures.Object(t, fixtures.Tree(t, line)), "code")))
	}
	return out
}

// loader.json: the codes PHP cannot load, the path-like codes it can, the two currency lists and
// the three helper functions.
func TestConformanceLoader(t *testing.T) {
	shortlistCurrencies := map[string]bool{}
	for _, c := range cases(t, "loader.json") {
		id := text(fixtures.Get(c, "id"))
		t.Run(id, func(t *testing.T) {
			switch id {
			case "country-unknown-xx", "country-empty-code", "country-alpha3-code":
				lookupFails(t, map[string]string{"country-unknown-xx": "xx", "country-empty-code": "", "country-alpha3-code": "usa"}[id])
			case "country-uppercase-code":
				upper, err := countries.Lookup("EG")
				if err != nil {
					t.Fatal(err)
				}
				lower, _ := countries.Lookup("eg")
				fixtures.Equal(t, fixtures.JSON(t, upper), fixtures.JSON(t, lower), "EG against eg")
			case "country-traversal-same-record", "country-traversal-translations-raw",
				"country-traversal-translations-hydrated", "country-traversal-outside-package":
				// PHP builds a file path from the code, so "./nl" and "../translations/eg" load other
				// files of the package. The port takes country codes only, and reports every such code
				// as unknown (the diverged row countries.loader.country_path).
				code := map[string]string{
					"country-traversal-same-record":           "./nl",
					"country-traversal-translations-raw":      "../translations/eg",
					"country-traversal-translations-hydrated": "../translations/eg",
					"country-traversal-outside-package":       "../../../../package",
				}[id]
				lookupFails(t, code)
			case "currency-loader-shortlist":
				value := fixtures.Object(t, fixtures.Get(c, "value"))
				keys := value.Keys()
				if !slices.IsSorted(keys) {
					t.Errorf("PHP's short currency list is not sorted: %v", keys)
				}
				for _, key := range keys {
					if code, _ := fixtures.Get(value, key).(string); code != key {
						t.Errorf("PHP's short list maps %s to %s", key, code)
					}
					shortlistCurrencies[key] = true
				}
				fixtures.Equal(t, fixtures.JSON(t, countries.CurrencyCodes()), listTree(keys), "CurrencyCodes")
			case "currency-loader-longlist":
				longlistCurrencies(t, fixtures.Object(t, fixtures.Get(c, "value")))
			case "currency-loader-default-argument-is-shortlist", "helper-currencies":
				// PHP's currencies() and CurrencyLoader::currencies() give the same short list.
				value := fixtures.Object(t, fixtures.Get(c, "value"))
				if value.Len() != len(shortlistCurrencies) {
					t.Errorf("%s: PHP's list has %d currencies, the short list %d", id, value.Len(), len(shortlistCurrencies))
				}
				attr.Each(value, func(code string, alias any) bool {
					if alias != code || !shortlistCurrencies[code] {
						t.Errorf("%s: PHP maps %s to %v; the short list has it: %v", id, code, alias, shortlistCurrencies[code])
					}
					return true
				})
			case "helper-country", "helper-country-hydrated":
				// PHP's country() returns the raw record, and country($code, true) the attributes of the
				// hydrated one: the same record either way.
				code := "eg"
				if id == "helper-country-hydrated" {
					code = "EG"
				}
				country, err := countries.Lookup(code)
				if err != nil {
					t.Fatal(err)
				}
				fixtures.Equal(t, fixtures.JSON(t, country), fixtures.Get(c, "value"), "Lookup("+code+")")
			case "helper-countries", "helper-countries-longlist":
				// PHP's countries() keys its list by the code and holds each record unhydrated.
				code, list := "eg", countries.Shortlist()
				if id == "helper-countries-longlist" {
					code, list = "sg", countries.All()
				}
				value := fixtures.Object(t, fixtures.Get(c, "value"))
				keys := make([]any, 0, len(list))
				for _, country := range list {
					keys = append(keys, strings.ToLower(country.Alpha2()))
				}
				fixtures.Equal(t, keys, fixtures.Get(value, "keys"), "the codes of "+id)
				for _, country := range list {
					if strings.EqualFold(country.Alpha2(), code) {
						fixtures.Equal(t, fixtures.JSON(t, country), fixtures.Get(value, code), code+" in "+id)
						return
					}
				}
				t.Errorf("%s has no %s", id, code)
			case "helper-currencies-longlist":
				longlistCurrencies(t, fixtures.Object(t, fixtures.Get(c, "value")))
			case "country-named-like-the-long-list-raw", "country-named-like-the-long-list", "country-named-like-the-short-list":
				// countries.loader.code_named_like_a_list: PHP reads resources/data/<code>.json, so
				// 'longlist' gives it the long list as one record: raw, the 250 entries; hydrated, a
				// country without mandatory attributes. A code has two letters in the port.
				raw := fixtures.Object(t, fixtures.Get(c, "value"))
				if id == "country-named-like-the-long-list-raw" {
					if fixtures.Get(raw, "ok") != true || fixtures.Get(raw, "value") != int64(250) {
						t.Fatalf("PHP's country('longlist', false) is no longer the 250 entries: %s", fixtures.Show(raw))
					}
				} else if fixtures.Get(raw, "ok") == true || fixtures.Get(raw, "error") != "Exception" {
					t.Fatalf("PHP no longer throws for a code named like a list: %s", fixtures.Show(raw))
				}
				lookupFails(t, map[string]string{
					"country-named-like-the-long-list-raw": "longlist",
					"country-named-like-the-long-list":     "longlist",
					"country-named-like-the-short-list":    "SHORTLIST",
				}[id])
			default:
				t.Fatalf("no Go check for the loader case %s", id)
			}
		})
	}
}

func lookupFails(t *testing.T, code string) {
	t.Helper()
	c, err := countries.Lookup(code)
	if !errors.Is(err, countries.ErrInvalidCountry) || !c.IsZero() {
		t.Errorf("Lookup(%q) = %v, %v; want ErrInvalidCountry and the zero value", code, c, err)
	}
}

// listTree is a list of strings as a tree.
func listTree(values []string) any {
	list := make([]any, len(values))
	for i, v := range values {
		list[i] = v
	}
	return list
}

// longlistCurrencies checks Currencies() and LookupCurrency against PHP's detailed currency list:
// the JSON as PHP returns it, keys in their order, and each getter's answer by itself.
func longlistCurrencies(t *testing.T, php *attr.Object) {
	t.Helper()
	all := countries.Currencies()
	if len(all) != php.Len() {
		t.Errorf("Currencies has %d entries, PHP %d", len(all), php.Len())
	}
	listed := map[string]countries.Currency{}
	for _, currency := range all {
		listed[currency.Code()] = currency
	}
	attr.Each(php, func(code string, details any) bool {
		currency, err := countries.LookupCurrency(code)
		if err != nil {
			t.Errorf("LookupCurrency(%s): %v", code, err)
			return true
		}
		fixtures.Equal(t, fixtures.JSON(t, currency), details, "currency "+code)
		got, _ := attr.Marshal(fixtures.JSON(t, currency))
		if php, _ := attr.Marshal(details); !bytes.Equal(got, php) {
			t.Errorf("LookupCurrency(%s) JSON = %s, PHP %s", code, got, php)
		}
		record := fixtures.Object(t, details)
		numeric := int64(0) // PHP's data spells the numeric code as an integer here, and as a zero-padded text elsewhere
		switch n := fixtures.Get(record, "iso_4217_numeric").(type) {
		case int64:
			numeric = n
		case string:
			parsed, err := strconv.Atoi(n)
			if err != nil {
				t.Errorf("currency %s: PHP spells iso_4217_numeric as %q, which is no number", code, n)
			}
			numeric = int64(parsed)
		default:
			t.Errorf("currency %s: PHP spells iso_4217_numeric as %#v, neither an integer nor a text", code, n)
		}
		name := "" // PHP leaves the name null for a currency that has none
		switch n := fixtures.Get(record, "iso_4217_name").(type) {
		case nil:
		case string:
			name = n
		default:
			t.Errorf("currency %s: PHP spells iso_4217_name as %#v, neither a text nor null", code, n)
		}
		minor, isInt := fixtures.Get(record, "iso_4217_minor_unit").(int64)
		if !isInt {
			t.Errorf("currency %s: PHP spells iso_4217_minor_unit as %#v, not an integer", code, fixtures.Get(record, "iso_4217_minor_unit"))
		}
		if currency.Code() != code || currency.Name() != name || currency.Numeric() != numeric || currency.MinorUnit() != minor {
			t.Errorf("LookupCurrency(%s) gives %q %d %q %d; PHP %s", code, currency.Code(), currency.Numeric(), currency.Name(), currency.MinorUnit(), fixtures.Show(details))
		}
		// Currencies() holds that same value: a Currency compares by all it holds.
		if listed[code] != currency {
			t.Errorf("Currencies() holds another %s than LookupCurrency: %q %q %d %d", code, listed[code].Code(), listed[code].Name(), listed[code].Numeric(), listed[code].MinorUnit())
		}
		return true
	})
}

// whereCase is one case of where.json. The arguments stay the JSON text the fixture holds, so the
// value reaches Where as PHP's json_decode received it: re-encoding a parsed tree could turn a
// whole float into an integer.
type whereCase struct {
	ID    string `json:"id"`
	Value struct {
		Args  []json.RawMessage `json:"args"`
		Codes []string          `json:"codes"`
	} `json:"value"`
}

// where.json: CountryLoader::where() over the long list, for every operator, the wildcards and the
// type edges.
func TestConformanceWhere(t *testing.T) {
	var doc struct {
		Cases []whereCase `json:"cases"`
	}
	if err := json.Unmarshal(fixtures.Read(t, fixturesDir, "where.json"), &doc); err != nil || len(doc.Cases) == 0 {
		t.Fatalf("where.json: %v, %d cases", err, len(doc.Cases))
	}
	for _, c := range doc.Cases {
		t.Run(c.ID, func(t *testing.T) {
			args := c.Value.Args
			if len(args) < 2 || len(args) > 3 {
				t.Fatalf("where %s: %d arguments", c.ID, len(args))
			}
			operator, compare := "=", args[len(args)-1]
			if len(args) == 3 {
				if err := json.Unmarshal(args[1], &operator); err != nil {
					t.Fatal(err)
				}
			}
			path := fixtures.Tree(t, args[0])
			var got []countries.Country
			var err error
			switch p := path.(type) {
			case nil:
				got, err = countries.WherePath(nil, operator, compare)
			case string:
				got, err = countries.Where(p, operator, compare)
			case []any:
				got, err = countries.WherePath(whereSegments(t, p), operator, compare)
			default:
				t.Fatalf("where %s: the path is %s", c.ID, fixtures.Show(path))
			}
			if c.ID == "where-unknown-operator-falls-back-to-equality" {
				// PHP compares with = for an operator it does not know; the port reports it
				// (countries.loader.where).
				if !errors.Is(err, countries.ErrInvalidOperator) {
					t.Errorf("an unknown operator gave %v, want ErrInvalidOperator", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if gotCodes := lowerCodes(got); !slices.Equal(gotCodes, c.Value.Codes) {
				t.Errorf("Where %s %s %s: Go matches %d countries %v, PHP %d %v", fixtures.Show(path), operator,
					compare, len(gotCodes), gotCodes, len(c.Value.Codes), c.Value.Codes)
			}
		})
	}
}

// whereSegments is a path the fixture gives as an array of segments, as PHP's where() also takes.
func whereSegments(t *testing.T, path []any) []string {
	t.Helper()
	segments := make([]string, len(path))
	for i, segment := range path {
		switch s := segment.(type) {
		case string:
			segments[i] = s
		case int64:
			segments[i] = strconv.FormatInt(s, 10)
		default:
			t.Fatalf("a path segment is %s", fixtures.Show(segment))
		}
	}
	return segments
}

// country.json, construct: PHP's constructor and its six mandatory attributes.
func TestConformanceCountryConstruct(t *testing.T) {
	for _, c := range section(t, fixtureObject(t, "country.json"), "construct") {
		id := text(fixtures.Get(c, "id"))
		result := fixtures.Object(t, fixtures.Get(c, "result"))
		t.Run(id, func(t *testing.T) {
			attributes, _ := fixtures.Go(fixtures.Get(c, "attributes")).(map[string]any)
			_, err := countries.New(attributes) // PHP's empty attributes are [], which is no map
			switch {
			case fixtures.Get(result, "ok") == true && err != nil:
				t.Errorf("New: %v; PHP constructs the country", err)
			case fixtures.Get(result, "ok") != true && !errors.Is(err, countries.ErrMissingAttributes):
				t.Errorf("New: %v; PHP throws %v", err, fixtures.Get(result, "error"))
			}
		})
	}
}

// country.json, attributes: get() with and without a default, and what set() does.
func TestConformanceCountryAttributes(t *testing.T) {
	eg := egypt(t)
	for _, c := range section(t, fixtureObject(t, "country.json"), "attributes") {
		id := text(fixtures.Get(c, "id"))
		value := fixtures.Get(c, "value")
		t.Run(id, func(t *testing.T) {
			switch {
			case id == "country-get-null-returns-all-attributes", id == "country-get-attributes":
				if value != true {
					t.Fatal("PHP's get(null) or getAttributes() is not Egypt's record; the fixture changed")
				}
				// PHP returns the attributes array itself: compare the map the port returns.
				if got, want := eg.Attributes(), fixtures.Go(egyptAttributes(t)); !reflect.DeepEqual(got, want) {
					t.Errorf("Attributes() = %s, PHP %s", fixtures.Show(got), fixtures.Show(want))
				}
			case strings.HasPrefix(id, "country-get:"):
				key := strings.TrimPrefix(id, "country-get:")
				result := fixtures.Object(t, value)
				got, found := eg.Get(key)
				// PHP's default comes back for a key that is missing or null; a null the path reaches is a value.
				if missing := text(fixtures.Get(result, "with-default")) == "DEFAULT"; missing == found {
					t.Errorf("Get(%q): found = %v, PHP %s", key, found, map[bool]string{true: "found a value", false: "returned the default"}[!missing])
				}
				if found {
					fixtures.Equal(t, fixtures.JSON(t, got), fixtures.Get(result, "value"), "Get("+key+")")
				}
			case id == "country-set-literal-dotted-key":
				set, err := eg.With("a.b", "literal_dotted")
				if err != nil {
					t.Fatal(err)
				}
				if got, _ := set.Get("a.b"); got != "literal_dotted" {
					t.Errorf(`With("a.b", …) then Get("a.b") = %v`, got)
				}
				if _, exists := set.Attributes()["a.b"]; !exists {
					t.Error(`"a.b" is not a top-level attribute after With`)
				}
			case id == "country-set-null-then-get-uses-default":
				set, _ := eg.With("null_key", nil)
				if got, found := set.Get("null_key"); found || got != nil {
					t.Errorf(`Get("null_key") after With(…, nil) = %v, %v; want not found, as PHP returns the default`, got, found)
				}
			case id == "country-set-overwrites-and-getters-follow":
				set, _ := eg.With("capital", "New Capital")
				if got, _ := set.Get("capital"); got != "New Capital" || set.Capital() != "New Capital" {
					t.Errorf(`With("capital", "New Capital"): Get %v, Capital %q`, got, set.Capital())
				}
			case id == "country-set-returns-the-same-instance":
				// PHP's set() changes the object in place. With returns a copy and leaves the original.
				set, err := eg.With("k", 1)
				if err != nil {
					t.Fatal(err)
				}
				if got, found := set.Get("k"); !found || got != int64(1) {
					t.Errorf(`With("k", 1): Get("k") = %v, %v`, got, found)
				}
				if _, found := eg.Get("k"); found {
					t.Error("With changed the original country")
				}
			case id == "country-set-attributes-replaces-without-validation":
				// PHP's setAttributes() replaces every attribute without the constructor's check; the
				// port builds countries through New, which keeps the check.
				if _, err := countries.New(map[string]any{"foo": "bar"}); !errors.Is(err, countries.ErrMissingAttributes) {
					t.Errorf("New with one attribute: %v; want ErrMissingAttributes", err)
				}
			default:
				t.Fatalf("no Go check for the attribute case %s", id)
			}
		})
	}
}

// egyptAttributes is Egypt's own record, as PHP decoded it from its file.
func egyptAttributes(t *testing.T) any {
	t.Helper()
	for _, line := range fixtures.Lines(t, fixturesDir, "country_file.jsonl") {
		row := fixtures.Object(t, fixtures.Tree(t, line))
		if text(fixtures.Get(row, "code")) == "EG" {
			return fixtures.Get(row, "attributes")
		}
	}
	t.Fatal("country_file.jsonl has no Egypt")
	return nil
}

// country.json, by_code: the getters that take a language or currency code.
func TestConformanceCountryByCode(t *testing.T) {
	eg, _ := countries.Lookup("eg")
	ch, _ := countries.Lookup("ch")
	us, _ := countries.Lookup("us")
	aq, _ := countries.Lookup("aq")
	short := newFromList(t, "shortlist.jsonl", "eg")
	shortAQ := newFromList(t, "shortlist.jsonl", "aq")
	// Countries with attributes an application set, as PHP's set() stores them.
	twoCurrencies := modified(t, "eg", "currency", json.RawMessage(`{"EUR": {"iso_4217_code": "EUR"}, "USD": {"iso_4217_code": "USD"}}`))
	literalNative := modified(t, "be", "name.native.eng.common", "literal-native")
	literalOfficial := modified(t, "be", "name.native.deu.official", "literal-official")
	literalLanguage := modified(t, "be", "languages.nld", "LITERAL-DUTCH")
	literalLanguageOtherCase := modified(t, "be", "languages.NLD", "UPPER-LITERAL")
	literalCurrency := modified(t, "eg", "currency.USD", json.RawMessage(`{"iso_4217_code": "USD", "literal": true}`))
	literalCurrencyOtherCase := modified(t, "eg", "currency.usd", []any{"lower-case-literal"})
	finalSigma := modified(t, "be", "languages", json.RawMessage(`{"fra": "fallback", "\u03b1\u03c2": "final sigma", "\u03c3": "medial sigma", "\u03bf\u03b4\u03bf\u03c2": "street"}`))
	tldMap := modified(t, "be", "tld", json.RawMessage(`{"first": ".test"}`))
	dottedLanguages := json.RawMessage(`{"first": "fallback", "alt": {"name": "path"}, "alt.name": "literal"}`)
	dottedLanguage := modified(t, "be", "languages", dottedLanguages)
	dottedLanguageTopLiteral := modified(t, "be", "languages", dottedLanguages, "languages.alt.name", "top-literal")
	dottedLanguageScalar := modified(t, "be", "languages", json.RawMessage(`{"eng": "plain", "eng.x": "flat"}`))
	dottedLanguageInt := modified(t, "be", "languages", json.RawMessage(`{"eng": {"x": 1}, "eng.x": "flat"}`))
	dottedNative := modified(t, "be", "name.native", json.RawMessage(`{"deu": {"common": {"deep": "nested"}, "deu.common": "flat"}, "deu.common": "literal"}`))
	dottedCurrency := modified(t, "eg", "currency", json.RawMessage(`{"EGP": {"iso_4217_code": "EGP", "EGP.x": "flat"}, "EGP.x": "other"}`))
	dottedCurrencyArray := modified(t, "eg", "currency", json.RawMessage(`{"EGP": {"iso_4217_code": {"deep": "d"}}}`))
	callingCodeIntFirst := modified(t, "be", "dialling.calling_code", []any{123}, "calling_code", []any{"flat"})
	callingCodeFalsyFirst := modified(t, "be", "dialling.calling_code", []any{"0"}, "calling_code", []any{"flat"})
	callingCodeNullDialling := modified(t, "be", "dialling.calling_code", nil)
	callingCodeStringFlat := modified(t, "be", "dialling.calling_code", []any{}, "calling_code", "20")
	callingCodeBoolFirst := modified(t, "be", "dialling.calling_code", []any{true})
	nullNativeField := modified(t, "be", "name.native.deu.common", nil)
	nullLiteralLanguage := modified(t, "be", "languages.fra", nil)
	nullFirstLanguage := modified(t, "be", "languages", json.RawMessage(`{"fra": null, "deu": "German", "nld": "Dutch"}`))
	literalLanguageKey := modified(t, "eg", "languages.ara", "literal")
	calls := map[string]func() any{
		"country-native-name-eg-ara":                         func() any { return eg.NativeNameIn("ara") },
		"country-native-name-eg-upper":                       func() any { return eg.NativeNameIn("ARA") },
		"country-native-name-ch-deu":                         func() any { return ch.NativeNameIn("deu") },
		"country-native-name-ch-upper":                       func() any { return ch.NativeNameIn("DEU") },
		"country-native-name-ch-unknown-falls-back-to-first": func() any { return ch.NativeNameIn("zzz") },
		"country-native-name-ch-none":                        func() any { return ch.NativeName() },
		"country-native-name-shortlist-shape":                func() any { return []string{short.NativeName(), short.NativeNameIn("deu")} },
		"country-native-official-name-ch-fra":                func() any { return ch.NativeOfficialNameIn("fra") },
		"country-native-official-name-ch-upper":              func() any { return ch.NativeOfficialNameIn("FRA") },
		"country-native-official-name-ch-unknown":            func() any { return ch.NativeOfficialNameIn("zzz") },
		"country-native-official-name-shortlist-shape":       func() any { return short.NativeOfficialName() },
		"country-language-ch-fra":                            func() any { return ch.LanguageIn("fra") },
		"country-language-ch-upper":                          func() any { return ch.LanguageIn("FRA") },
		"country-language-ch-unknown-falls-back-to-first":    func() any { return ch.LanguageIn("zzz") },
		"country-language-us-upper":                          func() any { return us.LanguageIn("ENG") },
		"country-language-aq-has-none":                       func() any { return []string{aq.Language(), aq.LanguageIn("eng")} },
		"country-language-shortlist-shape":                   func() any { return short.Language() },
		"country-currency-eg-lower":                          func() any { return eg.CurrencyIn("egp") },
		"country-currency-eg-upper":                          func() any { return eg.CurrencyIn("EGP") },
		"country-currency-eg-unknown-falls-back-to-first":    func() any { return eg.CurrencyIn("zzz") },
		"country-currency-aq-has-none":                       func() any { return []countries.Currency{aq.Currency(), aq.CurrencyIn("ZZZ")} },
		"country-currency-shortlist-shape":                   func() any { return short.Currency() },
		"country-calling-code-shortlist-shape":               func() any { return []string{short.Dialling().CallingCode(), shortAQ.Dialling().CallingCode()} },
		// A record with two currencies tells the named lookup from the fallback to the first currency.
		"country-currency-named-second-of-two": func() any {
			return []countries.Currency{twoCurrencies.CurrencyIn("usd"), twoCurrencies.CurrencyIn("EUR"), twoCurrencies.CurrencyIn("chf"), twoCurrencies.Currency(), twoCurrencies.CurrencyIn("zzz")}
		},
		// Country::get() finds a literal top-level key before it walks the dotted path.
		"country-native-name-literal-dotted-key": func() any {
			return []string{literalNative.NativeNameIn("ENG"), literalNative.NativeNameIn("deu"), literalNative.NativeName()}
		},
		"country-native-official-name-literal-dotted-key": func() any {
			return []string{literalOfficial.NativeOfficialNameIn("DEU"), literalOfficial.NativeOfficialNameIn("fra")}
		},
		"country-language-literal-dotted-key": func() any {
			return []string{literalLanguage.LanguageIn("NLD"), literalLanguage.LanguageIn("fra"), literalLanguage.LanguageIn("ENG")}
		},
		"country-language-literal-dotted-key-other-case": func() any { return literalLanguageOtherCase.LanguageIn("nld") },
		"country-currency-literal-dotted-key":            func() any { return literalCurrency.CurrencyIn("usd") },
		"country-currency-literal-dotted-key-other-case": func() any { return literalCurrencyOtherCase.CurrencyIn("usd") },
		// PHP's mb_strtolower keeps a word's final sigma.
		"country-language-final-sigma": func() any {
			return []string{finalSigma.LanguageIn("\u0391\u03a3"), finalSigma.LanguageIn("\u03a3"), finalSigma.LanguageIn("\u039f\u0394\u039f\u03a3"), finalSigma.LanguageIn("\u03c3")}
		},
		// A list getter on a map the application set itself: PHP returns the map.
		"country-tld-on-a-map": func() any { return []any{tldMap.TLD(), tldMap.TLDs()} },
		// PHP interpolates the code into a dotted path, so a code with dots in it walks on.
		"country-language-dotted-code": func() any {
			return []string{dottedLanguage.LanguageIn("ALT.NAME"), dottedLanguageTopLiteral.LanguageIn("ALT.NAME"), dottedLanguageScalar.LanguageIn("ENG.X")}
		},
		"country-language-dotted-code-int": func() any { return dottedLanguageInt.LanguageIn("ENG.X") },
		"country-native-name-dotted-code":  func() any { return dottedNative.NativeNameIn("DEU.COMMON") },
		"country-currency-dotted-code": func() any {
			return []countries.Currency{dottedCurrency.CurrencyIn("EGP.X"), dottedCurrencyArray.CurrencyIn("EGP.ISO_4217_CODE")}
		},
		// current(get('dialling.calling_code', [])) ?: ...: a truthy value that is not a string throws.
		"country-calling-code-truthy-int-first": func() any { return callingCodeIntFirst.Dialling().CallingCode() },
		"country-calling-code-falsy-first":      func() any { return callingCodeFalsyFirst.Dialling().CallingCode() },
		"country-calling-code-null-dialling":    func() any { return callingCodeNullDialling.Dialling().CallingCode() },
		"country-calling-code-string-flat":      func() any { return callingCodeStringFlat.Dialling().CallingCode() },
		"country-calling-code-bool-first":       func() any { return callingCodeBoolFirst.Dialling().CallingCode() },
		// A null on the way falls through ?? or ?:, as a missing key does.
		"country-native-name-null-field": func() any { return []string{nullNativeField.NativeNameIn("DEU"), nullNativeField.NativeNameIn("deu")} },
		"country-language-null-literal":  func() any { return nullLiteralLanguage.LanguageIn("FRA") },
		"country-language-null-first":    func() any { return []string{nullFirstLanguage.LanguageIn("fra"), nullFirstLanguage.Language()} },
		// A literal dotted key next to the map: Country::get() finds it before it walks the path.
		"country-language-literal-key-beside-the-map": func() any {
			literal, _ := literalLanguageKey.Get("languages.ara")
			return []string{text(literal), literalLanguageKey.LanguageIn("ara"), literalLanguageKey.LanguageIn("ARA"), literalLanguageKey.LanguageIn("deu")}
		},
	}
	for _, c := range section(t, fixtureObject(t, "country.json"), "by_code") {
		id := text(fixtures.Get(c, "id"))
		result := fixtures.Object(t, fixtures.Get(c, "result"))
		t.Run(id, func(t *testing.T) {
			call, ok := calls[id]
			if !ok {
				t.Fatalf("no Go call for %s", id)
			}
			got := fixtures.JSON(t, call())
			value := fixtures.Get(result, "value")
			threw, recorded := phpThrewByCode[id]
			phpThrew := fixtures.Get(result, "ok") != true
			switch {
			case phpThrew && id == "country-currency-shortlist-shape":
				phpThrewTypeError(t, id, result)
				// PHP throws for the short list's scalar (countries.loader.countries_shortlist_hydrated);
				// the port gives the currency by its code.
				fixtures.Equal(t, got, fixtures.Tree(t, []byte(`{"iso_4217_code":"EGP"}`)), id)
			case phpThrew && id == "country-calling-code-shortlist-shape":
				phpThrewTypeError(t, id, result)
				// PHP throws for the short list's scalar (countries.loader.countries_shortlist_hydrated);
				// the port gives the code, and none for Antarctica.
				fixtures.Equal(t, got, fixtures.Tree(t, []byte(`["20",""]`)), id)
			case phpThrew && recorded:
				phpThrewTypeError(t, id, result)
				// PHP throws a TypeError from a getter declared ?string or ?array that finds another
				// type (countries.country.get_zero_valued_codes), or from current() for a scalar
				// (countries.loader.countries_shortlist_hydrated); the port answers its zero value.
				fixtures.Equal(t, got, fixtures.Tree(t, []byte(threw)), id)
			case phpThrew:
				phpThrewTypeError(t, id, result)
				t.Fatalf("PHP threw %v; no diverged row of parity.toml records %s", fixtures.Get(result, "error"), id)
			default:
				fixtures.Equal(t, got, byCodeExpect(t, id, value), id)
			}
		})
	}
}

// byCodeExpect is PHP's answer where the port's shape differs from a value: no string for a null, and
// the one element of country-tld-on-a-map that the diverged row
// countries.country.getters_on_reshaped_attributes records. It fails for a value of another type or
// shape than the fixture says, so that a conversion cannot hide a mismatch.
func byCodeExpect(t *testing.T, id string, value any) any {
	t.Helper()
	switch id {
	case "country-native-name-shortlist-shape", "country-language-aq-has-none", "country-language-null-first":
		list, ok := value.([]any)
		if !ok {
			t.Fatalf("%s: PHP answered %#v where the port gives a list; no diverged row records it", id, value)
		}
		for i, item := range list {
			converted, ok := stringOrNull(item)
			if !ok {
				t.Fatalf("%s: PHP answered %#v where the port gives a string; no diverged row records it", id, item)
			}
			list[i] = converted
		}
		return list
	case "country-language-shortlist-shape":
		converted, ok := stringOrNull(value)
		if !ok {
			t.Fatalf("%s: PHP answered %#v where the port gives a string; no diverged row records it", id, value)
		}
		return converted
	case "country-tld-on-a-map":
		// PHP's getTlds() returns the map the application set, where TLDs, a list of strings, gives
		// none. The rest of the answer is held to what the fixture says, so the substitution covers
		// that one element and nothing else.
		fixtures.Equal(t, value, fixtures.Tree(t, []byte(`[".test", {"first": ".test"}]`)), id)
		return []any{".test", nil}
	}
	if value == nil {
		return "" // a string getter that answers null
	}
	return value
}

// stringOrNull is what a string getter gives for PHP's value: the value for a string, an empty
// string for a null, and false for anything else, which no diverged row records.
func stringOrNull(value any) (any, bool) {
	if value == nil {
		return "", true
	}
	if _, ok := value.(string); ok {
		return value, true
	}
	return nil, false
}

// A string getter's conversion takes a string and a null, and refuses a value of another type, for
// which no diverged row records what the port gives.
func TestStringOrNullRefusesAnotherType(t *testing.T) {
	for _, v := range []any{int64(42), false, []any{"x"}} {
		if got, ok := stringOrNull(v); ok {
			t.Errorf("stringOrNull(%#v) = %#v, true; want it refused", v, got)
		}
	}
	if got, ok := stringOrNull(nil); !ok || got != "" {
		t.Errorf("stringOrNull(nil) = %#v, %v; want an empty string", got, ok)
	}
	if got, ok := stringOrNull("x"); !ok || got != "x" {
		t.Errorf("stringOrNull(%q) = %#v, %v; want the string", "x", got, ok)
	}
}

// modified is a fresh country with attributes changed as PHP's set() stores them, pairs of a key and
// its value, without the check the port's With makes: the fixtures hold what PHP's getters answer
// for records the port's With would refuse.
func modified(t *testing.T, code string, pairs ...any) countries.Country {
	t.Helper()
	country, err := countries.Lookup(code)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		if country, err = countries.SetUnchecked(country, pairs[i].(string), pairs[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	return country
}

// newFromList builds the country a short or long list record makes, as PHP's new Country() does.
func newFromList(t *testing.T, file, code string) countries.Country {
	t.Helper()
	for _, line := range fixtures.Lines(t, fixturesDir, file) {
		row := fixtures.Object(t, fixtures.Tree(t, line))
		if text(fixtures.Get(row, "code")) == code {
			c, err := countries.New(fixtures.Go(fixtures.Get(row, "attributes")).(map[string]any))
			if err != nil {
				t.Fatal(err)
			}
			return c
		}
	}
	t.Fatalf("%s has no %s", file, code)
	return countries.Country{}
}

// country.json, translations: the merged translations and the lookups by language code.
func TestConformanceCountryTranslations(t *testing.T) {
	for _, c := range section(t, fixtureObject(t, "country.json"), "translations") {
		id := text(fixtures.Get(c, "id"))
		code := strings.TrimPrefix(id, "country-translations-")
		t.Run(id, func(t *testing.T) {
			country, err := countries.Lookup(code)
			if err != nil {
				t.Fatal(err)
			}
			fixtures.Equal(t, fixtures.JSON(t, country.Translations()), fixtures.Get(c, "all"), "Translations")
			// attr.Equal ignores an object's key order, and ksort() is about that order.
			got, _ := attr.Marshal(fixtures.JSON(t, country.Translations()))
			if php, _ := attr.Marshal(fixtures.Get(c, "all")); !bytes.Equal(got, php) {
				t.Errorf("Translations = %s, PHP %s", got, php)
			}
			for key, call := range map[string]func() countries.Translation{
				"eng":     func() countries.Translation { return country.TranslationIn("eng") },
				"ENG":     func() countries.Translation { return country.TranslationIn("ENG") },
				"none":    func() countries.Translation { return country.Translation() },
				"unknown": func() countries.Translation { return country.TranslationIn("zzz") },
			} {
				fixtures.Equal(t, fixtures.JSON(t, call()), fixtures.Get(c, key), "Translation "+key)
			}
			// Every language of the merged translations, asked for by name.
			named := fixtures.Object(t, fixtures.Get(c, "named"))
			if named.Len() != country.Translations().Len() {
				t.Errorf("%d languages are named, PHP %d", country.Translations().Len(), named.Len())
			}
			attr.Each(named, func(language string, want any) bool {
				fixtures.Equal(t, fixtures.JSON(t, country.TranslationIn(language)), want, "Translation "+language)
				return true
			})
		})
	}
}

// phpThrewByCode is the port's answer where PHP threw in the lookups by code, as JSON: each one is
// the zero value of the getter's type, which the diverged rows record.
var phpThrewByCode = map[string]string{
	"country-language-dotted-code-int":      `""`,
	"country-native-name-dotted-code":       `""`,
	"country-calling-code-truthy-int-first": `""`,
	"country-calling-code-bool-first":       `""`,
	// A flat string where PHP calls current(): the port gives it as the code.
	"country-calling-code-string-flat": `"20"`,
}

// country.json, translations_after_set: native names the application set, merged and sorted as
// PHP's array_merge() and ksort() do them, and asked for by name.
func TestConformanceTranslationsAfterSet(t *testing.T) {
	natives := func(t *testing.T, value any) countries.Country { return modified(t, "aq", "name.native", value) }
	aq, err := countries.Lookup("aq")
	if err != nil {
		t.Fatal(err)
	}
	records := map[string]countries.Country{
		"country-translation-native-scalar":          natives(t, json.RawMessage(`{"fra": "oops"}`)),
		"country-translation-native-list":            natives(t, json.RawMessage(`{"fra": ["test"]}`)),
		"country-translation-native-null":            natives(t, json.RawMessage(`{"fra": null}`)),
		"country-translations-numeric-native-key":    natives(t, json.RawMessage(`{"10": {"common": "ten", "official": "ten"}}`)),
		"country-translations-integer-native-keys":   natives(t, json.RawMessage(`{"20": {"common": "twenty"}, "10": {"common": "ten"}, "-2": {"common": "minus two"}}`)),
		"country-translations-integer-key-limits":    natives(t, json.RawMessage(`{"9223372036854775808": {"common": "over"}, "-9223372036854775808": {"common": "under"}, "05": {"common": "padded"}, "20": {"common": "twenty"}}`)),
		"country-translations-native-list-of-lists":  natives(t, json.RawMessage(`[{"common": "first"}, {"common": "second"}]`)),
		"country-translation-native-names-scalar":    natives(t, "oops"),
		"country-translations-sort-order":            natives(t, json.RawMessage(`{"20": {"common": "key 20"}, "11": {"common": "key 11"}, "9": {"common": "key 9"}, "8": {"common": "key 8"}, "7": {"common": "key 7"}, "6": {"common": "key 6"}, "5": {"common": "key 5"}, "4": {"common": "key 4"}, "3": {"common": "key 3"}, "2": {"common": "key 2"}, "10": {"common": "key 10"}, "-0": {"common": "key -0"}, "1.5": {"common": "key 1.5"}, "1e3": {"common": "key 1e3"}, "05": {"common": "key 05"}}`)),
		"country-translations-overflow-integer-keys": natives(t, json.RawMessage(`{"9223372036854775809": {"common": "higher"}, "9223372036854775808": {"common": "lower"}}`)),
		"country-translations-circular-keys":         natives(t, json.RawMessage(`{" 10": {"common": "spaced ten"}, "!": {"common": "bang"}, "10": {"common": "ten"}}`)),
		"country-translations-decimal-zero-key":      natives(t, json.RawMessage(`{"+0.1": {"common": "plus tenth"}, "0.": {"common": "zero point"}}`)),
		"country-translations-tied-overflow-keys":    modified(t, "eg", "name.native", json.RawMessage(`{"9223372036854775809": {"common": "9223372036854775809"}, "9223372036854775808.0": {"common": "9223372036854775808.0"}, "9223372036854775808": {"common": "9223372036854775808"}}`)),
	}
	for _, c := range section(t, fixtureObject(t, "country.json"), "translations_after_set") {
		id := text(fixtures.Get(c, "id"))
		country, ok := records[id]
		if !ok {
			t.Fatalf("no Go record for %s", id)
		}
		result := fixtures.Object(t, fixtures.Get(c, "result"))
		value := fixtures.Get(result, "value")
		t.Run(id, func(t *testing.T) {
			if fixtures.Get(result, "ok") != true {
				phpThrewTypeError(t, id, result)
			}
			switch {
			case fixtures.Get(result, "ok") != true && id == "country-translation-native-scalar":
				// PHP's getTranslation('fra') is declared array and throws for the native name the
				// application set to a string, which getTranslations() returns as it is. The port's
				// TranslationIn returns that value as it holds it, and the other languages are as
				// before (countries.country.getters_on_reshaped_attributes). PHP answers for 'deu' on
				// the same record: {"common":"Antarktis","official":"Antarktika"}.
				fixtures.Equal(t, fixtures.JSON(t, []countries.Translation{country.TranslationIn("fra"), country.TranslationIn("deu"), aq.TranslationIn("deu")}), fixtures.Tree(t, []byte(`["oops", {"common":"Antarktis","official":"Antarktika"}, {"common":"Antarktis","official":"Antarktika"}]`)), id)
			case fixtures.Get(result, "ok") != true && id == "country-translation-native-names-scalar":
				// The same TypeError from getNativeNames(): the port gives no native names.
				if b, _ := json.Marshal(country.NativeNames()); string(b) != "null" {
					t.Errorf("NativeNames() = %s, want null", b)
				}
				if b, _ := json.Marshal(natives(t, "0").NativeNames()); string(b) != "null" {
					t.Errorf("NativeNames() for \"0\" = %s, want null", b)
				}
			case fixtures.Get(result, "ok") != true:
				t.Fatalf("PHP threw %v; no diverged row of parity.toml records %s", fixtures.Get(result, "error"), id)
			case id == "country-translation-native-list":
				named, _ := country.Translations().Get("fra")
				fixtures.Equal(t, fixtures.JSON(t, []countries.Translation{country.TranslationIn("fra"), named}), value, id)
			case id == "country-translation-native-null":
				// A null native name is passed over by ??, as a missing language is.
				fixtures.Equal(t, fixtures.JSON(t, country.TranslationIn("fra")), value, id)
			default:
				want := fixtures.Object(t, value)
				if all := fixtures.Get(want, "all"); all != nil {
					fixtures.Equal(t, fixtures.JSON(t, country.Translations()), all, "Translations")
					// attr.Equal ignores an object's key order, and ksort() is about that order. For keys
					// whose comparison is no consistent order it is the port's own
					// (countries.country.translations_circular_keys).
					if id != "country-translations-circular-keys" && id != "country-translations-tied-overflow-keys" {
						got, _ := attr.Marshal(fixtures.JSON(t, country.Translations()))
						if php, _ := attr.Marshal(all); !bytes.Equal(got, php) {
							t.Errorf("Translations keys %s, PHP %s", got, php)
						}
					}
				}
				if named := fixtures.Get(want, "named"); named != nil {
					// Every language of the result, asked for by name.
					asked := fixtures.Object(t, named)
					if asked.Len() != country.Translations().Len() {
						t.Errorf("%d languages are named, PHP %d", country.Translations().Len(), asked.Len())
					}
					attr.Each(asked, func(language string, want any) bool {
						fixtures.Equal(t, fixtures.JSON(t, country.TranslationIn(language)), want, "Translation "+language)
						return true
					})
				}
				if fixtures.Get(want, "none") != nil {
					fixtures.Equal(t, fixtures.JSON(t, country.Translation()), fixtures.Get(want, "none"), "Translation()")
				}
				if want := fixtures.Get(want, "minus_two"); want != nil {
					// getTranslation('-2'): PHP turns the code into the integer key -2, which the merge renumbered.
					fixtures.Equal(t, fixtures.JSON(t, country.TranslationIn("-2")), want, "Translation(-2)")
				}
			}
		})
	}
}

// country.json, runtime_lists: time zones, locales and the three assets for a country whose code
// PHP's DateTimeZone, ResourceBundle and file lookups each treat differently.
func TestConformanceCountryRuntimeLists(t *testing.T) {
	for _, c := range section(t, fixtureObject(t, "country.json"), "runtime_lists") {
		id, code := text(fixtures.Get(c, "id")), text(fixtures.Get(c, "code"))
		t.Run(id, func(t *testing.T) {
			eg := egypt(t)
			// PHP's set() changes the code whatever it does to the mandatory attributes.
			country, err := countries.SetUnchecked(eg, "iso_3166_1_alpha2", code)
			if err != nil {
				t.Fatal(err)
			}
			for _, list := range []struct {
				key  string
				got  func() []string
				name string
			}{
				{"timezones", country.Timezones, "Timezones"},
				{"locales", country.Locales, "Locales"},
			} {
				result := fixtures.Object(t, fixtures.Get(c, list.key))
				if fixtures.Get(result, "ok") == true {
					fixtures.Equal(t, fixtures.JSON(t, list.got()), fixtures.Get(result, "value"), list.name)
					continue
				}
				// PHP rejects a code that is not two letters long with a ValueError; the port gives
				// an empty list.
				phpThrewClass(t, list.name, result, "ValueError")
				if got := list.got(); got == nil || len(got) != 0 {
					t.Errorf("%s for %q = %#v; PHP throws %v", list.name, code, got, fixtures.Get(result, "error"))
				}
			}
			// The assets are files named after the lowercased code; PHP returns null when there is none.
			checkAsset(t, "flag", fixtures.Get(c, "flag"), func() ([]byte, error) {
				svg, err := flags.SVG(code)
				return []byte(svg), err
			})
			checkAsset(t, "geojson", fixtures.Get(c, "geojson"), func() ([]byte, error) { return geojson.Lookup(code) })
			set, err := divisions.Lookup(code)
			switch want := fixtures.Get(c, "divisions"); {
			case want == nil:
				// PHP returns null for a code that names no file. Every such code here is unknown to
				// the port, which reports it instead of returning nothing.
				if !errors.Is(err, countries.ErrInvalidCountry) {
					t.Errorf("divisions for %q: %d, %v; want ErrInvalidCountry, where PHP returns null", code, set.Len(), err)
				}
			case err != nil || int64(set.Len()) != want:
				t.Errorf("divisions for %q: %d, %v; PHP %v", code, set.Len(), err, want)
			}
		})
	}
}

// checkAsset compares an asset's digest with the one the fixture carries. No digest means PHP found
// no file and returned null; the port then reports ErrInvalidCountry, and no other error passes.
func checkAsset(t *testing.T, name string, digest any, load func() ([]byte, error)) {
	t.Helper()
	data, err := load()
	if err := compareAssetDigest(name, digest, data, err); err != nil {
		t.Error(err)
	}
}

func compareAssetDigest(name string, digest any, data []byte, err error) error {
	if digest == nil {
		if !errors.Is(err, countries.ErrInvalidCountry) {
			return fmt.Errorf("%s: %v; want ErrInvalidCountry, where PHP returns null", name, err)
		}
		return nil
	}
	want, ok := digest.(string)
	if !ok {
		return fmt.Errorf("%s: fixture digest is %T, want a string or null", name, digest)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if got := sha256Hex(data); got != want {
		return fmt.Errorf("%s hashes to %s, PHP's file to %s", name, got, want)
	}
	return nil
}

func TestCompareAssetDigest(t *testing.T) {
	data := []byte("asset")
	missing := countries.ErrInvalidCountry
	for _, test := range []struct {
		name   string
		digest any
		err    error
		want   string
	}{
		{"matches", sha256Hex(data), nil, ""},
		{"missing", nil, missing, ""},
		{"null for a present asset", nil, nil, "want ErrInvalidCountry"},
		{"bool for a missing asset", false, missing, "fixture digest is bool"},
		{"empty string for a missing asset", "", missing, missing.Error()},
		{"wrong digest", sha256Hex(nil), nil, "hashes to"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := compareAssetDigest(test.name, test.digest, data, test.err)
			if test.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("compareAssetDigest = %v, want an error containing %q", err, test.want)
			}
		})
	}
}
