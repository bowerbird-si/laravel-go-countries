package countries_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
)

// egypt is the country the upstream README documents value by value.
func egypt(t *testing.T) countries.Country {
	t.Helper()
	c, err := countries.Lookup("eg")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLookupIgnoresCase(t *testing.T) {
	for _, code := range []string{"eg", "EG", "Eg", "eG"} {
		if c, err := countries.Lookup(code); err != nil || c.Alpha2() != "EG" {
			t.Errorf("Lookup(%q) = %v, %v", code, c, err)
		}
	}
	// PHP's mb_strtolower maps the Kelvin sign to k.
	if c, err := countries.Lookup("\u212ae"); err != nil || c.Alpha2() != "KE" {
		t.Errorf("Lookup(Kelvin sign + e) = %v, %v", c, err)
	}
	for _, code := range []string{"", "xx", "usa", "u", "e g", "eg ", "İt", "İT", "ｅｇ", "longlist", "shortlist", "../data/longlist", "eg/../eg", ".", "eg.json"} {
		c, err := countries.Lookup(code)
		if !errors.Is(err, countries.ErrInvalidCountry) || !c.IsZero() {
			t.Errorf("Lookup(%q) = %v, %v; want ErrInvalidCountry and the zero value", code, c, err)
		}
		if countries.Valid(code) {
			t.Errorf("Valid(%q) = true", code)
		}
	}
	if !countries.Valid("nl") || !countries.Valid("NL") {
		t.Error("Valid(nl) = false")
	}
}

func TestLookupAndAllHoldSeparateRecords(t *testing.T) {
	// Five countries differ between their own file and the long list. PHP keeps both, and so does the port.
	var listNL, listLB, listSG, listAQ countries.Country
	for _, c := range countries.All() {
		switch c.Alpha2() {
		case "NL":
			listNL = c
		case "LB":
			listLB = c
		case "SG":
			listSG = c
		case "AQ":
			listAQ = c
		}
	}
	nl, _ := countries.Lookup("nl")
	lb, _ := countries.Lookup("lb")
	sg, _ := countries.Lookup("sg")
	aq, _ := countries.Lookup("aq")
	if got, want := nl.Extra().VATRates().Reduced(), []float64{9}; !reflect.DeepEqual(got, want) || !reflect.DeepEqual(listNL.Extra().VATRates().Reduced(), []float64{6}) {
		t.Errorf("Netherlands reduced VAT: file %v, long list %v; want [9] and [6]", got, listNL.Extra().VATRates().Reduced())
	}
	if lb.Extra().IOC() != "LBN" || listLB.Extra().IOC() != "LIB" || sg.Extra().IOC() != "SGP" || listSG.Extra().IOC() != "SIN" {
		t.Errorf("IOC codes: Lebanon %q / %q, Singapore %q / %q (file / long list)", lb.Extra().IOC(), listLB.Extra().IOC(), sg.Extra().IOC(), listSG.Extra().IOC())
	}
	if v, ok := aq.Get("currency"); ok {
		t.Errorf(`Antarctica's file holds currency: null; Get("currency") = %#v, %v`, v, ok)
	}
	if v, ok := listAQ.Get("currency"); !ok || len(v.([]any)) != 0 {
		t.Errorf(`Antarctica in the long list holds currency: []; Get("currency") = %#v, %v`, v, ok)
	}
	mv, _ := countries.Lookup("mv")
	if v, ok := mv.Get("extra.data_protection"); !ok || v != false {
		t.Errorf(`Maldives data_protection from its file = %#v, %v; want false`, v, ok)
	}
	if mv.Extra().DataProtection() != "" {
		t.Errorf("Maldives DataProtection = %q; PHP returns the boolean false there, the port reports no regime", mv.Extra().DataProtection())
	}
}

func TestEgyptMatchesTheUpstreamDocumentation(t *testing.T) {
	eg := egypt(t)
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"name", eg.Name(), "Egypt"},
		{"string", eg.String(), "Egypt"},
		{"official name", eg.OfficialName(), "Arab Republic of Egypt"},
		{"native name", eg.NativeName(), "مصر"},
		{"native official name", eg.NativeOfficialName(), "جمهورية مصر العربية"},
		{"alpha-2", eg.Alpha2(), "EG"},
		{"alpha-3", eg.Alpha3(), "EGY"},
		{"numeric", eg.NumericCode(), "818"},
		{"demonym", eg.Demonym(), "Egyptian"},
		{"capital", eg.Capital(), "Cairo"},
		{"tld", eg.TLD(), ".eg"},
		{"tlds", eg.TLDs(), []string{".eg", ".مصر"}},
		{"alt spellings", eg.AltSpellings(), []string{"EG", "Arab Republic of Egypt"}},
		{"language", eg.Language(), "Arabic"},
		{"languages", eg.Languages().Keys(), []string{"ara"}},
		{"continent", eg.Geo().Continent(), "Africa"},
		{"continents", eg.Geo().Continents().Keys(), []string{"AF"}},
		{"postal code", eg.Geo().UsesPostalCode(), countries.True},
		{"latitude", eg.Geo().Latitude(), "27 00 N"},
		{"longitude", eg.Geo().Longitude(), "30 00 E"},
		{"latitude desc", eg.Geo().LatitudeDesc(), "26.756103515625"},
		{"longitude desc", eg.Geo().LongitudeDesc(), "29.86229705810547"},
		{"max latitude", eg.Geo().MaxLatitude(), "31.916667"},
		{"max longitude", eg.Geo().MaxLongitude(), "36.333333"},
		{"min latitude", eg.Geo().MinLatitude(), "20.383333"},
		{"min longitude", eg.Geo().MinLongitude(), "24.7"},
		{"area", eg.Geo().Area(), float64(1002450)},
		{"region", eg.Geo().Region(), "Africa"},
		{"subregion", eg.Geo().Subregion(), "Northern Africa"},
		{"world region", eg.Geo().WorldRegion(), "EMEA"},
		{"region code", eg.Geo().RegionCode(), "002"},
		{"subregion code", eg.Geo().SubregionCode(), "015"},
		{"landlocked", eg.Geo().Landlocked(), countries.False},
		{"borders", eg.Geo().Borders(), []string{"ISR", "LBY", "SDN"}},
		{"independence", eg.Geo().Independence(), "Yes"},
		{"calling code", eg.Dialling().CallingCode(), "20"},
		{"calling codes", eg.Dialling().CallingCodes(), []string{"20"}},
		{"national prefix", eg.Dialling().NationalPrefix(), "0"},
		{"national number length", eg.Dialling().NationalNumberLength(), int64(9)},
		{"national number lengths", eg.Dialling().NationalNumberLengths(), []int64{9}},
		{"destination code length", eg.Dialling().NationalDestinationCodeLength(), int64(2)},
		{"destination code lengths", eg.Dialling().NationalDestinationCodeLengths(), []int64{2}},
		{"international prefix", eg.Dialling().InternationalPrefix(), "00"},
		{"geoname id", eg.Extra().GeonameID(), int64(357994)},
		{"edgar", eg.Extra().EDGAR(), "H2"},
		{"itu", eg.Extra().ITU(), "EGY"},
		{"marc", eg.Extra().MARC(), "ua"},
		{"wmo", eg.Extra().WMO(), "EG"},
		{"ds", eg.Extra().DS(), "ET"},
		{"fifa", eg.Extra().FIFA(), "EGY"},
		{"fips", eg.Extra().FIPS(), "EG"},
		{"gaul", eg.Extra().GAUL(), int64(40765)},
		{"ioc", eg.Extra().IOC(), "EGY"},
		{"cowc", eg.Extra().COWC(), "EGY"},
		{"cown", eg.Extra().COWN(), int64(651)},
		{"fao", eg.Extra().FAO(), int64(59)},
		{"imf", eg.Extra().IMF(), int64(469)},
		{"ar5", eg.Extra().AR5(), "MAF"},
		{"address format", eg.Extra().AddressFormat(), "{{recipient}}\n{{street}}\n{{postalcode}} {{city}}\n{{country}}"},
		{"eu member", eg.Extra().EUMember(), countries.Unknown},
		{"vat rates", eg.Extra().VATRates().IsZero(), true},
		{"data protection", eg.Extra().DataProtection(), "Other"},
		{"emoji", eg.Emoji(), "🇪🇬"},
		{"currency code", eg.Currency().Code(), "EGP"},
		{"currency name", eg.Currency().Name(), "Egyptian Pound"},
		{"currency numeric", eg.Currency().Numeric(), int64(818)},
		{"currency minor unit", eg.Currency().MinorUnit(), int64(2)},
		{"currencies", eg.Currencies().Keys(), []string{"EGP"}},
		{"timezones", eg.Timezones(), []string{"Africa/Cairo"}},
		{"locales", eg.Locales(), []string{"ar_EG"}},
	}
	for _, check := range checks {
		if !reflect.DeepEqual(check.got, check.want) {
			t.Errorf("%s = %#v, want %#v", check.name, check.got, check.want)
		}
	}
}

func TestNamesAndLanguagesWithACode(t *testing.T) {
	ch, _ := countries.Lookup("CH")
	for _, c := range []struct{ got, want string }{
		{ch.NativeNameIn("gsw"), "Schweiz"}, {ch.NativeNameIn("GSW"), "Schweiz"}, {ch.NativeNameIn("deu"), "Suisse"},
		{ch.NativeName(), "Suisse"}, {ch.NativeNameIn(""), "Suisse"},
		{ch.NativeOfficialNameIn("ita"), "Confederazione Svizzera"}, {ch.NativeOfficialNameIn("ITA"), "Confederazione Svizzera"},
		{ch.NativeOfficialName(), "Confédération suisse"},
		{ch.LanguageIn("roh"), "Romansh"}, {ch.LanguageIn("ROH"), "Romansh"}, {ch.LanguageIn("deu"), "French"},
		{ch.Language(), "French"}, {ch.LanguageIn(""), "French"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	// German is "gsw" here, and the first native language is French; "deu" is no Swiss language, so it falls back.
	if keys := ch.NativeNames().Keys(); !reflect.DeepEqual(keys, []string{"fra", "gsw", "ita", "roh"}) {
		t.Errorf("Swiss native names keyed %v", keys)
	}
	if keys := ch.Languages().Keys(); !reflect.DeepEqual(keys, []string{"fra", "gsw", "ita", "roh"}) {
		t.Errorf("Swiss languages keyed %v", keys)
	}
	if _, ok := ch.Languages().Get("GSW"); ok {
		t.Error(`Languages().Get("GSW") found a language: the exact lookup is case-sensitive`)
	}
	if name, ok := ch.Languages().Get("gsw"); !ok || name != "Swiss German" {
		t.Errorf(`Languages().Get("gsw") = %q, %v`, name, ok)
	}
	be, _ := countries.Lookup("be")
	if c := be.CurrencyIn("usd"); c.Code() != "EUR" {
		t.Errorf(`Belgium's CurrencyIn("usd") = %q: PHP falls back to the first currency`, c.Code())
	}
	if c := be.CurrencyIn("eUr"); c.Code() != "EUR" || c.MinorUnit() != 2 {
		t.Errorf(`Belgium's CurrencyIn("eUr") = code %q, minor unit %d`, c.Code(), c.MinorUnit())
	}
	if _, ok := be.Currencies().Get("usd"); ok {
		t.Error(`Belgium has a currency "usd"`)
	}
}

func TestTranslations(t *testing.T) {
	eg := egypt(t)
	keys := eg.Translations().Keys()
	if want := []string{"ara", "cym", "deu", "eng", "fin", "fra", "hrv", "ita", "jpn", "nld", "por", "rus", "spa"}; !reflect.DeepEqual(keys, want) {
		t.Errorf("Egypt's translation keys = %v, want %v", keys, want)
	}
	if ara, _ := eg.Translations().Get("ara"); ara.Common() != "مصر" || ara.Official() != "جمهورية مصر العربية" {
		t.Errorf("ara = %v: the native names override the translation file", ara)
	}
	// PHP compares the code case-sensitively: "ENG" is not a key, so the first sorted entry answers.
	if got := eg.TranslationIn("ENG"); got.Common() != "مصر" {
		t.Errorf(`TranslationIn("ENG") = %v, want the first sorted entry (ara) as PHP answers`, got)
	}
	if eng := eg.TranslationIn("eng"); eng.Common() != "Egypt" || eng.Official() != "Arab Republic of Egypt" {
		t.Errorf(`TranslationIn("eng") = %v`, eng)
	}
	if got := eg.Translation(); got != eg.TranslationIn("ara") {
		t.Errorf("Translation() = %v, want the first sorted entry", got)
	}
	if got, ok := eg.Translations().Get("ENG"); ok || got != (countries.Translation{}) {
		t.Errorf(`Translations().Get("ENG") = %v, %v; want the zero value and false`, got, ok)
	}
	if tr := (countries.Country{}).TranslationIn("eng"); tr != (countries.Translation{}) {
		t.Error("the zero value has a translation")
	}
	b, _ := json.Marshal(eg.Translations())
	if !strings.HasPrefix(string(b), `{"ara":{"common":"مصر","official":"جمهورية مصر العربية"},"cym":`) {
		t.Errorf("Translations JSON = %.80s", b)
	}
}

func TestGettersWherePHPThrows(t *testing.T) {
	us, _ := countries.Lookup("us")
	if us.Extra().EDGAR() != "" {
		t.Errorf("US EDGAR = %q: the data holds the integer 0, which makes PHP's getter throw", us.Extra().EDGAR())
	}
	if v, ok := us.Get("extra.edgar"); !ok || v != int64(0) {
		t.Errorf(`Get("extra.edgar") = %#v, %v: Get keeps the integer`, v, ok)
	}
	va, _ := countries.Lookup("va")
	if va.Geo().Area() != 0.44 {
		t.Errorf("Vatican area = %v, want 0.44: PHP's integer getter throws for it", va.Geo().Area())
	}
	xk, _ := countries.Lookup("xk")
	if xk.Dialling().NationalNumberLength() != 0 || xk.Dialling().NationalDestinationCodeLength() != 0 {
		t.Error("Kosovo has no national number lengths; PHP's singular getters throw for the null")
	}
	for _, code := range []string{"gl", "ng", "za"} {
		c, _ := countries.Lookup(code)
		if c.Dialling().InternationalPrefix() != "" {
			t.Errorf("%s international prefix = %q: the data holds the integer 0", code, c.Dialling().InternationalPrefix())
		}
	}
	ss, _ := countries.Lookup("ss")
	if ss.Dialling().InternationalPrefix() != "0" {
		t.Errorf("South Sudan international prefix = %q, want the string \"0\"", ss.Dialling().InternationalPrefix())
	}
	tl, _ := countries.Lookup("tl")
	if tl.Dialling().InternationalPrefix() != "None" {
		t.Errorf("Timor-Leste international prefix = %q, want the string \"None\" the data holds", tl.Dialling().InternationalPrefix())
	}
}

func TestTristate(t *testing.T) {
	if countries.Unknown.Known() || countries.Unknown.True() || countries.Unknown.False() || countries.Unknown.String() != "" || !countries.Unknown.IsZero() {
		t.Error("Unknown behaves like a known value")
	}
	if !countries.True.Known() || !countries.True.True() || countries.True.False() || countries.True.String() != "true" || countries.True.IsZero() {
		t.Error("True behaves wrong")
	}
	if !countries.False.Known() || countries.False.True() || !countries.False.False() || countries.False.String() != "false" {
		t.Error("False behaves wrong")
	}
	for v, want := range map[countries.Tristate]string{countries.Unknown: "null", countries.True: "true", countries.False: "false"} {
		b, _ := json.Marshal(v)
		if string(b) != want {
			t.Errorf("json of %v = %s, want %s", v, b, want)
		}
	}
	gb, _ := countries.Lookup("gb")
	fr, _ := countries.Lookup("fr")
	if gb.Extra().EUMember() != countries.False || fr.Extra().EUMember() != countries.True || egypt(t).Extra().EUMember() != countries.Unknown {
		t.Error("EU membership: GB false, FR true, EG unknown")
	}
	bq, _ := countries.Lookup("bq")
	ch, _ := countries.Lookup("ch")
	if bq.Geo().Landlocked() != countries.Unknown || egypt(t).Geo().Landlocked() != countries.False || ch.Geo().Landlocked() != countries.True {
		t.Error("Landlocked: BQ unknown, EG false, CH true")
	}
	if xk, _ := countries.Lookup("xk"); xk.Geo().UsesPostalCode() != countries.Unknown {
		t.Error("Kosovo postal code is unknown")
	}
}

func TestGet(t *testing.T) {
	eg := egypt(t)
	if v, ok := eg.Get("geo.continent.AF"); !ok || v != "Africa" {
		t.Errorf(`Get("geo.continent.AF") = %#v, %v`, v, ok)
	}
	if v, ok := eg.Get("dialling.calling_code.0"); !ok || v != "20" {
		t.Errorf(`Get("dialling.calling_code.0") = %#v, %v`, v, ok)
	}
	if v, ok := eg.Get("extra.eu_member"); !ok || v != nil {
		t.Errorf(`Get("extra.eu_member") = %#v, %v, want a null that is found`, v, ok)
	}
	if v, ok := eg.Get("does.not.exist"); ok || v != nil {
		t.Errorf(`Get("does.not.exist") = %#v, %v, want not found`, v, ok)
	}
	if v, ok := eg.Get("geo"); !ok || reflect.TypeOf(v).Kind() != reflect.Map {
		t.Errorf(`Get("geo") = %T, %v`, v, ok)
	}
	if v, ok := eg.Get(""); ok {
		t.Errorf(`Get("") = %#v, %v; want not found`, v, ok)
	}
	if v, ok := eg.Get("geo.area"); !ok || v != int64(1002450) {
		t.Errorf(`Get("geo.area") = %#v, %v: an int stays an int`, v, ok)
	}
	// A returned value is a copy: changing it leaves the record alone.
	v, _ := eg.Get("geo.borders")
	v.([]any)[0] = "changed"
	if eg.Geo().Borders()[0] != "ISR" {
		t.Error("a change through Get reached the record")
	}
	// A path that is not there is walked a segment at a time and never split: a missing path of one
	// megabyte allocates nothing.
	long := strings.Repeat("a.", 1<<19)
	if v, ok := eg.Get(long); ok || v != nil {
		t.Errorf("Get of a missing path of one megabyte = %#v, %v", v, ok)
	}
	if bytes := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_, _ = eg.Get(long)
		}
	}).AllocedBytesPerOp(); bytes != 0 {
		t.Errorf("Get of a missing path of one megabyte allocates %d bytes per call: it splits the path", bytes)
	}
	// A key that is not an index of a list is read in place: a missing index allocates nothing.
	if bytes := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_, _ = eg.Get("alt_spellings.unknown")
		}
	}).AllocedBytesPerOp(); bytes != 0 {
		t.Errorf("Get of a missing index of a list allocates %d bytes per call", bytes)
	}

	var zero countries.Country
	if v, ok := zero.Get("name"); ok || v != nil || zero.Attributes() != nil {
		t.Errorf("the zero value has attributes: %#v, %v", v, ok)
	}
}

// A list's index is read without wrapping, on every architecture: a key whose digits would wrap a
// 32-bit int into another element's index names no element, from Get and from Where.
func TestAListIndexPastTheListIsNotFound(t *testing.T) {
	eg := egypt(t)
	for _, key := range []string{"2147483648", "4294967296", "4294967298", "99999999999999999999"} {
		if v, ok := eg.Get("alt_spellings." + key); ok {
			t.Errorf("Get(alt_spellings.%s) found %#v", key, v)
		}
		if found, err := countries.Where("dialling.calling_code."+key, "=", "20"); err != nil || len(found) != 0 {
			t.Errorf("Where(dialling.calling_code.%s = 20) found %d countries, %v; want none", key, len(found), err)
		}
	}
	if v, ok := eg.Get("alt_spellings.0"); !ok || v != eg.AltSpellings()[0] {
		t.Errorf("Get(alt_spellings.0) = %#v, %v; want %q", v, ok, eg.AltSpellings()[0])
	}
	if found, err := countries.Where("dialling.calling_code.0", "=", "20"); err != nil || len(found) != 1 || found[0].Alpha2() != "EG" {
		t.Errorf("Where(dialling.calling_code.0 = 20) found %d countries, %v; want Egypt", len(found), err)
	}
}

// The integer getters give the data's integer whole, as an int64, on every architecture: a value
// past 32 bits, which the shipped data never has, is not narrowed to the machine's int, where it
// would wrap on a 32-bit one. PHP returns these values from its getters. The assignments fail to
// compile if a getter goes back to int.
func TestIntGettersKeepTheDataWhole(t *testing.T) {
	var (
		_ int64   = countries.Extra{}.GeonameID()
		_ int64   = countries.Extra{}.GAUL()
		_ int64   = countries.Extra{}.COWN()
		_ int64   = countries.Extra{}.FAO()
		_ int64   = countries.Extra{}.IMF()
		_ int64   = countries.Dialling{}.NationalNumberLength()
		_ []int64 = countries.Dialling{}.NationalNumberLengths()
		_ int64   = countries.Dialling{}.NationalDestinationCodeLength()
		_ []int64 = countries.Dialling{}.NationalDestinationCodeLengths()
		_ int64   = countries.Currency{}.Numeric()
		_ int64   = countries.Currency{}.MinorUnit()
	)
	eg := egypt(t)
	w := func(key string, value any) countries.Country {
		t.Helper()
		set, err := eg.With(key, value)
		if err != nil {
			t.Fatalf("With(%s): %v", key, err)
		}
		return set
	}
	for _, c := range []struct {
		name string
		got  int64
		want int64
	}{
		{"GeonameID", w("extra.geonameid", int64(4294967296)).Extra().GeonameID(), 4294967296},
		{"NationalNumberLength", w("dialling.national_number_lengths", []any{int64(4294967297)}).Dialling().NationalNumberLength(), 4294967297},
		{"NationalDestinationCodeLength", w("dialling.national_destination_code_lengths", []any{int64(4294967298)}).Dialling().NationalDestinationCodeLength(), 4294967298},
	} {
		if c.got != c.want {
			t.Errorf("%s of a value past 32 bits = %d, want %d", c.name, c.got, c.want)
		}
	}
	if got := w("dialling.national_number_lengths", []any{int64(4294967297)}).Dialling().NationalNumberLengths(); !slices.Equal(got, []int64{4294967297}) {
		t.Errorf("NationalNumberLengths of a value past 32 bits = %v", got)
	}
	cur := w("currency", map[string]any{"XXX": map[string]any{"iso_4217_code": "XXX", "iso_4217_numeric": int64(4294967299), "iso_4217_name": "None", "iso_4217_minor_unit": int64(4294967300)}}).Currency()
	if cur.Numeric() != 4294967299 || cur.MinorUnit() != 4294967300 {
		t.Errorf("Numeric and MinorUnit of values past 32 bits = %d, %d; want 4294967299 and 4294967300", cur.Numeric(), cur.MinorUnit())
	}
	// The JSON keeps the record's order, and a Go map's keys are sorted when the record is built.
	if b, _ := json.Marshal(cur); string(b) != `{"iso_4217_code":"XXX","iso_4217_minor_unit":4294967300,"iso_4217_name":"None","iso_4217_numeric":4294967299}` {
		t.Errorf("the JSON of that currency = %s", b)
	}
}

func TestCurrencyNumericStringRange(t *testing.T) {
	eg := egypt(t)
	for _, test := range []struct {
		numeric string
		want    int64
	}{
		{"036", 36},
		{"9223372036854775807", 9223372036854775807},
		{"9223372036854775808", 0},
		{"-9223372036854775808", -9223372036854775808},
		{"-9223372036854775809", 0},
	} {
		country, err := eg.With("currency", map[string]any{
			"XXX": map[string]any{"iso_4217_numeric": test.numeric},
		})
		if err != nil {
			t.Fatal(err)
		}
		currency := country.Currency()
		if got := currency.Numeric(); got != test.want {
			t.Errorf("Numeric() for %q = %d, want %d", test.numeric, got, test.want)
		}
		wantJSON := `{"iso_4217_numeric":"` + test.numeric + `"}`
		if got, err := json.Marshal(currency); err != nil || string(got) != wantJSON {
			t.Errorf("Marshal(%q) = %s, %v; want %s", test.numeric, got, err, wantJSON)
		}
	}
}

// Area is a float64, the port's own choice where PHP's ?int getter throws for any float. An integer
// beyond 2^53 can lose precision there, where PHP returns every integer exactly, and Get returns the
// data's exact value. PHP: getArea() of 9007199254740993 returns 9007199254740993, and of 23.0 and
// 2.02 throws a TypeError.
func TestAreaIsAFloat64(t *testing.T) {
	eg := egypt(t)
	set, err := eg.With("geo.area", int64(9007199254740993))
	if err != nil {
		t.Fatal(err)
	}
	if got := int64(set.Geo().Area()); got != 9007199254740992 {
		t.Errorf("Area() of 9007199254740993 = %d; want 9007199254740992, the nearest float64, the documented loss", got)
	}
	if v, _ := set.Get("geo.area"); v != int64(9007199254740993) {
		t.Errorf(`Get("geo.area") = %#v; want the exact integer, which PHP's getArea() returns too`, v)
	}
	if got := eg.Geo().Area(); got != 1002450 {
		t.Errorf("Egypt's area = %v, want 1002450", got)
	}
	monaco, err := countries.Lookup("mc")
	if err != nil {
		t.Fatal(err)
	}
	if got := monaco.Geo().Area(); got != 2.02 {
		t.Errorf("Monaco's area = %v, want 2.02, the fraction PHP's getter throws for", got)
	}
}

func TestNew(t *testing.T) {
	attrs := map[string]any{
		"name":               map[string]any{"common": "Testland", "official": "Republic of Testland", "native": map[string]any{"eng": map[string]any{"common": "Testland", "official": "Republic of Testland"}}},
		"iso_3166_1_alpha2":  "ZZ",
		"iso_3166_1_alpha3":  "TST",
		"iso_3166_1_numeric": "900",
		"capital":            "Test City",
		"geo":                map[string]any{"area": 12, "borders": []string{}},
	}
	c, err := countries.New(attrs)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name() != "Testland" || c.Alpha2() != "ZZ" || c.NumericCode() != "900" || c.Geo().Area() != 12 || c.Geo().Borders() == nil || len(c.Geo().Borders()) != 0 {
		t.Errorf("New: %q %q %q area %v borders %#v", c.Name(), c.Alpha2(), c.NumericCode(), c.Geo().Area(), c.Geo().Borders())
	}
	if tz, loc := c.Timezones(), c.Locales(); tz == nil || len(tz) != 0 || loc == nil || len(loc) != 0 {
		t.Error("A country coded ZZ has no time zones or locales; PHP gives [] for a code it does not know")
	}
	if data, _ := json.Marshal(c); !strings.HasPrefix(string(data), `{"capital":"Test City","geo":{"area":12,"borders":[]},"iso_3166_1_alpha2":"ZZ"`) {
		t.Errorf("New sorts the keys of a Go map: %s", data)
	}
	// PHP finds no time zones or locales for a code that is not spelled as the data spells them.
	for _, code := range []string{"us", "AA"} {
		custom, err := countries.New(map[string]any{
			"name": "Testland", "official_name": "Republic of Testland", "native_name": "Testland", "native_official_name": "Republic of Testland",
			"iso_3166_1_alpha2": code, "iso_3166_1_alpha3": "TST",
		})
		if err != nil {
			t.Fatal(err)
		}
		if tz, loc := custom.Timezones(), custom.Locales(); tz == nil || len(tz) != 0 || loc == nil || len(loc) != 0 {
			t.Errorf("custom country %q: time zones %#v, locales %#v", code, tz, loc)
		}
	}
	upper, _ := countries.New(map[string]any{
		"name": "Testland", "official_name": "Republic of Testland", "native_name": "Testland", "native_official_name": "Republic of Testland",
		"iso_3166_1_alpha2": "US", "iso_3166_1_alpha3": "TST",
	})
	if len(upper.Timezones()) == 0 || len(upper.Locales()) == 0 {
		t.Error("a custom country coded US has the time zones and locales of the United States, as PHP's getLocales finds them")
	}
	// PHP's constructor check: each of the six mandatory getters must return something empty() rejects.
	for name, attrs := range map[string]map[string]any{
		"no name":        {"name": map[string]any{"official": "x"}, "iso_3166_1_alpha2": "ZZ", "iso_3166_1_alpha3": "ZZZ"},
		"name 0":         {"name": map[string]any{"common": "0"}, "iso_3166_1_alpha2": "ZZ", "iso_3166_1_alpha3": "ZZZ"},
		"empty official": {"name": "x", "official_name": "", "native_name": "x", "native_official_name": "x", "iso_3166_1_alpha2": "ZZ", "iso_3166_1_alpha3": "ZZZ"},
		"no alpha-3":     {"name": "x", "official_name": "x", "native_name": "x", "native_official_name": "x", "iso_3166_1_alpha2": "ZZ"},
	} {
		if _, err := countries.New(attrs); !errors.Is(err, countries.ErrMissingAttributes) {
			t.Errorf("New with %s: %v, want ErrMissingAttributes", name, err)
		}
	}
	if _, err := countries.New(nil); !errors.Is(err, countries.ErrMissingAttributes) {
		t.Errorf("New(nil) = %v", err)
	}
	if _, err := countries.New(map[string]any{"name": make(chan int)}); !errors.Is(err, countries.ErrInvalidValue) {
		t.Errorf("New with a channel = %v, want ErrInvalidValue", err)
	}
}

func TestWithCopies(t *testing.T) {
	eg := egypt(t)
	copied, err := eg.With("capital", "Alexandria")
	if err != nil {
		t.Fatal(err)
	}
	if copied.Capital() != "Alexandria" || eg.Capital() != "Cairo" {
		t.Errorf("With: copy %q, original %q", copied.Capital(), eg.Capital())
	}
	// The key is taken literally, as PHP's set() takes it: "geo.area" is a new top-level attribute that
	// Get and the getters read before the path geo → area, so it shadows the nested area for both.
	shadowed, err := eg.With("geo.area", 1)
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := shadowed.Get("geo.area"); v != int64(1) {
		t.Errorf(`With("geo.area", 1): Get("geo.area") = %#v`, v)
	}
	if shadowed.Geo().Area() != 1 {
		t.Errorf(`With("geo.area", 1): Area = %v, want 1: the literal key shadows the path, as after PHP's set()`, shadowed.Geo().Area())
	}
	replaced, err := eg.With("geo", map[string]any{"area": 7})
	if err != nil {
		t.Fatal(err)
	}
	if replaced.Geo().Area() != 7 || eg.Geo().Area() != 1002450 {
		t.Errorf(`With("geo", …): area %v, original %v`, replaced.Geo().Area(), eg.Geo().Area())
	}
	list, err := eg.With("geo.borders", []string{"LBY"})
	if err != nil {
		t.Fatal(err)
	}
	if borders := list.Geo().Borders(); !reflect.DeepEqual(borders, []string{"LBY"}) {
		t.Errorf(`With("geo.borders", …) = %v`, borders)
	}
	if _, err := eg.With("name", ""); !errors.Is(err, countries.ErrMissingAttributes) {
		t.Errorf(`With("name", "") = %v, want ErrMissingAttributes`, err)
	}
	if _, err := eg.With("x", math.Inf(1)); !errors.Is(err, countries.ErrInvalidValue) {
		t.Errorf("With of +Inf = %v, want ErrInvalidValue", err)
	}
	zero, err := (countries.Country{}).With("name", "x")
	if !errors.Is(err, countries.ErrMissingAttributes) || !zero.IsZero() {
		t.Errorf("the zero value with one attribute = %v, %v", zero, err)
	}
}

func TestJSON(t *testing.T) {
	data, err := json.Marshal(egypt(t))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), `{"name":{"common":"Egypt","official":"Arab Republic of Egypt","native":{"ara":`) {
		t.Errorf("MarshalJSON = %.90s: keys keep the upstream order", data)
	}
	var decoded countries.Country
	if err := json.Unmarshal(data, &decoded); err != nil || decoded.Capital() != "Cairo" || decoded.Alpha2() != "EG" {
		t.Errorf("round trip: %v, %v", decoded, err)
	}
	if again, _ := json.Marshal(decoded); string(again) != string(data) {
		t.Errorf("round trip changed the JSON:\n%s\n%s", data, again)
	}
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil || !decoded.IsZero() {
		t.Errorf("null: %v, %v", decoded, err)
	}
	for _, bad := range []string{`{}`, `{"name":"only"}`, `{"name":"x","name":"y"}`, `[1]`, `{`} {
		before := egypt(t)
		if err := json.Unmarshal([]byte(bad), &before); err == nil {
			t.Errorf("Unmarshal(%s) succeeded", bad)
		} else if before.Capital() != "Cairo" {
			t.Errorf("Unmarshal(%s) changed the target on failure", bad)
		}
	}
	if b, _ := json.Marshal(countries.Country{}); string(b) != "null" {
		t.Errorf("the zero value marshals to %s", b)
	}
	// A record from the short list passes the constructor check, as it does in PHP.
	short, _ := json.Marshal(countries.Shortlist()[0])
	var fromShort countries.Country
	if err := json.Unmarshal(short, &fromShort); err != nil || fromShort.Alpha2() != "AD" {
		t.Errorf("a short list record does not round-trip: %v", err)
	}
	var list []countries.Country
	if err := json.Unmarshal([]byte(`[{"name":"Egypt","official_name":"Arab Republic of Egypt","native_name":"مصر","native_official_name":"جمهورية مصر العربية","iso_3166_1_alpha2":"EG","iso_3166_1_alpha3":"EGY","calling_code":"20","currency":"EGP","emoji":"🇪🇬"}]`), &list); err != nil || len(list) != 1 || list[0].Currency().Code() != "EGP" {
		t.Errorf("decoding a list: %v, %d", err, len(list))
	}
	if err := json.Unmarshal([]byte(`[{}]`), &list); err == nil {
		t.Error("decoding an invalid record into a list succeeded")
	}
}

func TestShortlist(t *testing.T) {
	short := countries.Shortlist()
	if len(short) != 250 || len(countries.All()) != 250 {
		t.Fatalf("Shortlist has %d and All %d countries, want 250", len(short), len(countries.All()))
	}
	if !slices.IsSortedFunc(countries.All(), func(a, b countries.Country) int { return strings.Compare(a.Alpha2(), b.Alpha2()) }) {
		t.Error("All is not in code order")
	}
	byCode := map[string]countries.Country{}
	for _, c := range short {
		byCode[c.Alpha2()] = c
	}
	eg := byCode["EG"]
	// The short list keeps names, codes, one calling code, one currency code and the emoji.
	if eg.Name() != "Egypt" || eg.OfficialName() != "Arab Republic of Egypt" || eg.NativeName() != "مصر" || eg.NativeOfficialName() != "جمهورية مصر العربية" {
		t.Errorf("short list Egypt: %q %q %q %q", eg.Name(), eg.OfficialName(), eg.NativeName(), eg.NativeOfficialName())
	}
	if eg.Alpha3() != "EGY" || eg.Emoji() != "🇪🇬" {
		t.Errorf("short list Egypt: %q %q", eg.Alpha3(), eg.Emoji())
	}
	// PHP throws a TypeError for getCurrency and getCallingCode on these records; here they answer.
	if cur := eg.Currency(); cur.Code() != "EGP" || cur.Name() != "" || cur.Numeric() != 0 || cur.MinorUnit() != 0 {
		t.Errorf("short list Egypt currency = code %q name %q numeric %d minor %d", cur.Code(), cur.Name(), cur.Numeric(), cur.MinorUnit())
	}
	if eg.CurrencyIn("zzz").Code() != "EGP" {
		t.Error("short list Egypt CurrencyIn falls back to the one currency")
	}
	if keys := eg.Currencies().Keys(); !reflect.DeepEqual(keys, []string{"EGP"}) {
		t.Errorf("short list Egypt currencies %v", keys)
	}
	if eg.Dialling().CallingCode() != "20" || eg.Dialling().CallingCodes() != nil {
		t.Errorf("short list Egypt calling code %q, codes %#v (PHP returns null for the plural)", eg.Dialling().CallingCode(), eg.Dialling().CallingCodes())
	}
	if eg.Geo().Area() != 0 || eg.Geo().Continent() != "" || eg.Extra().GeonameID() != 0 || eg.NativeNames().Len() != 0 || eg.Languages().Len() != 0 {
		t.Error("a short list record reported data it does not hold")
	}
	if tr := eg.TranslationIn("eng"); tr.Common() != "Egypt" {
		t.Errorf("short list Egypt English translation = %v", tr)
	}
	// Five countries have no calling code in the short list, and one has no currency; both are false there.
	for _, code := range []string{"AQ", "BV", "HM", "TF", "UM"} {
		if c := byCode[code]; c.Dialling().CallingCode() != "" {
			t.Errorf("%s calling code = %q", code, c.Dialling().CallingCode())
		}
	}
	if !byCode["AQ"].Currency().IsZero() || byCode["DO"].Dialling().CallingCode() != "1809" {
		t.Error("Antarctica has no currency; the Dominican Republic's first calling code is 1809")
	}
}

func TestCurrencies(t *testing.T) {
	all := countries.Currencies()
	codes := countries.CurrencyCodes()
	if len(all) != 156 || len(codes) != 156 || !slices.IsSorted(codes) {
		t.Fatalf("Currencies has %d entries, codes %d", len(all), len(codes))
	}
	for i, c := range all {
		if c.Code() != codes[i] {
			t.Fatalf("Currencies and CurrencyCodes disagree at %d", i)
		}
	}
	eur, err := countries.LookupCurrency("eur")
	if err != nil || eur.Code() != "EUR" || eur.Name() != "Euro" || eur.Numeric() != 978 || eur.MinorUnit() != 2 || eur.String() != "EUR" {
		t.Errorf("LookupCurrency(eur) = %v, %v", eur, err)
	}
	for _, code := range []string{"XXX", "", "EU", "eur ", "ßur"} {
		if _, err := countries.LookupCurrency(code); !errors.Is(err, countries.ErrInvalidCurrency) {
			t.Errorf("LookupCurrency(%q) = %v, want ErrInvalidCurrency", code, err)
		}
	}
	// The last country in All's order decides how a currency is described, as in PHP.
	aud, _ := countries.LookupCurrency("aud")
	if aud.Name() != "Australian Dollar" || aud.Numeric() != 36 {
		t.Errorf("AUD = %q %d: the last country with the currency in All's order describes it, as in PHP", aud.Name(), aud.Numeric())
	}
	if bob, _ := countries.LookupCurrency("BOB"); bob.Numeric() != 68 {
		t.Errorf("BOB numeric = %d", bob.Numeric())
	}
	all[0] = countries.Currency{}
	if countries.Currencies()[0].Code() != codes[0] {
		t.Error("Currencies returned its own slice")
	}
	if b, _ := json.Marshal(eur); string(b) != `{"iso_4217_code":"EUR","iso_4217_numeric":978,"iso_4217_name":"Euro","iso_4217_minor_unit":2}` {
		t.Errorf("currency JSON = %s", b)
	}
	if b, _ := json.Marshal(countries.Currency{}); string(b) != "null" {
		t.Errorf("the zero currency marshals to %s", b)
	}
}

func TestVATRates(t *testing.T) {
	be, _ := countries.Lookup("be")
	rates := be.Extra().VATRates()
	if rates.Standard() != 21 || !reflect.DeepEqual(rates.Reduced(), []float64{6, 12}) || rates.SuperReduced() != 0 || rates.Parking() != 12 || rates.IsZero() {
		t.Errorf("Belgium VAT = standard %v reduced %v super %v parking %v", rates.Standard(), rates.Reduced(), rates.SuperReduced(), rates.Parking())
	}
	if b, _ := json.Marshal(rates); string(b) != `{"standard":21,"reduced":[6,12],"super_reduced":null,"parking":12}` {
		t.Errorf("Belgium VAT JSON = %s", b)
	}
	lu, _ := countries.Lookup("lu")
	if rates := lu.Extra().VATRates(); rates.Standard() != 17 || !reflect.DeepEqual(rates.Reduced(), []float64{8, 14}) || rates.SuperReduced() != 3 || rates.Parking() != 12 {
		t.Errorf("Luxembourg VAT = standard %v reduced %v super-reduced %v parking %v", rates.Standard(), rates.Reduced(), rates.SuperReduced(), rates.Parking())
	}
	if b, _ := json.Marshal(egypt(t).Extra().VATRates()); string(b) != "null" {
		t.Errorf("Egypt has no VAT rates; JSON = %s", b)
	}
}

func TestTimezonesAndLocales(t *testing.T) {
	// The lists are a snapshot of the fixtures' PHP environment, and the conformance sweep compares
	// them with PHP country by country. These assertions hold in any recent time zone database and ICU.
	eg := egypt(t)
	if tz, loc := eg.Timezones(), eg.Locales(); !reflect.DeepEqual(tz, []string{"Africa/Cairo"}) || !reflect.DeepEqual(loc, []string{"ar_EG"}) {
		t.Errorf("Egypt: time zones %v, locales %v", tz, loc)
	}
	us, _ := countries.Lookup("us")
	if tz := us.Timezones(); len(tz) == 0 || !slices.IsSorted(tz) || !slices.Contains(tz, "America/New_York") || !slices.Contains(tz, "Pacific/Honolulu") {
		t.Errorf("US time zones = %v", tz)
	}
	if loc := us.Locales(); !slices.Contains(loc, "en_US") || !slices.IsSorted(loc) {
		t.Errorf("US locales = %v", loc)
	}
	bv, _ := countries.Lookup("bv")
	if tz := bv.Timezones(); tz == nil || len(tz) != 0 {
		t.Errorf("Bouvet Island time zones = %#v: a country without zones gives an empty slice, as PHP gives []", tz)
	}
	xk, _ := countries.Lookup("xk")
	if len(xk.Timezones()) != 0 || !slices.Contains(xk.Locales(), "sq_XK") {
		t.Errorf("Kosovo: time zones %v, locales %v", xk.Timezones(), xk.Locales())
	}
	tz := us.Timezones()
	tz[0] = "changed"
	if us.Timezones()[0] == "changed" {
		t.Error("Timezones returned the table's own slice")
	}
	for _, c := range countries.All() {
		for _, name := range c.Timezones() {
			if !strings.Contains(name, "/") {
				t.Errorf("%s has the time zone %q, not an IANA name", c.Alpha2(), name)
			}
		}
	}
	if (countries.Country{}).Timezones() != nil || (countries.Country{}).Locales() != nil {
		t.Error("the zero value has time zones or locales")
	}
}

func TestReturnedValuesAreCopies(t *testing.T) {
	eg := egypt(t)
	eg.AltSpellings()[0] = "changed"
	eg.TLDs()[0] = "changed"
	eg.Geo().Borders()[0] = "changed"
	eg.NativeNames().Keys()[0] = "changed"
	eg.Languages().Keys()[0] = "changed"
	eg.Extra().VATRates()
	be, _ := countries.Lookup("be")
	be.Extra().VATRates().Reduced()[0] = 9
	attrs := eg.Attributes()
	attrs["capital"] = "changed"
	attrs["geo"].(map[string]any)["borders"].([]any)[0] = "changed"
	fresh, _ := countries.Lookup("eg")
	if fresh.AltSpellings()[0] != "EG" || fresh.TLDs()[0] != ".eg" || fresh.Geo().Borders()[0] != "ISR" ||
		fresh.NativeNames().Keys()[0] != "ara" || fresh.Languages().Keys()[0] != "ara" || fresh.Capital() != "Cairo" {
		t.Error("a change through a returned value reached the shared record")
	}
	if fresh2, _ := countries.Lookup("be"); !reflect.DeepEqual(fresh2.Extra().VATRates().Reduced(), []float64{6, 12}) {
		t.Error("a change through Reduced reached the shared record")
	}
}

func TestConcurrentUse(t *testing.T) {
	codes := []string{"eg", "EG", "nl", "us", "ch", "be", "aq"}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 50 {
				c, err := countries.Lookup(codes[i%len(codes)])
				if err != nil {
					t.Error(err)
					return
				}
				c.Translations().Len()
				c.Geo().Borders()
				if _, err := countries.Where("geo.continent", "=", map[string]any{"AF": "Africa"}); err != nil {
					t.Error(err)
				}
				countries.All()
				countries.Shortlist()
				countries.Currencies()
			}
		})
	}
	wg.Wait()
}

// A Tristate no data gives is unknown in every sense.
func TestTristateOfNoData(t *testing.T) {
	v := countries.Tristate(99)
	if v.Known() || v.True() || v.False() || !v.IsZero() || v.String() != "" {
		t.Errorf("Tristate(99): Known %v, True %v, False %v, IsZero %v, %q", v.Known(), v.True(), v.False(), v.IsZero(), v.String())
	}
	if b, _ := json.Marshal(v); string(b) != "null" {
		t.Errorf("json of Tristate(99) = %s, want null", b)
	}
}

// A currency is the record the data holds, as PHP's getCurrency() returns that array: the JSON
// keeps a zero-padded numeric code, a key that is not an ISO 4217 field, and a field left out.
func TestCurrencyKeepsTheRecord(t *testing.T) {
	cc, _ := countries.Lookup("cc")
	aud := cc.Currency()
	if aud.Code() != "AUD" || aud.Numeric() != 36 || aud.Name() != "Australian dollar" || aud.MinorUnit() != 2 {
		t.Errorf("AUD: %q %v %q %v", aud.Code(), aud.Numeric(), aud.Name(), aud.MinorUnit())
	}
	if b, _ := json.Marshal(aud); string(b) != `{"iso_4217_code":"AUD","iso_4217_numeric":"036","iso_4217_name":"Australian dollar","iso_4217_minor_unit":2}` {
		t.Errorf("AUD JSON = %s", b)
	}
	eg := egypt(t)
	literal, err := eg.With("currency.USD", json.RawMessage(`{"iso_4217_code": "USD", "literal": true}`))
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := json.Marshal(literal.CurrencyIn("usd")); string(b) != `{"iso_4217_code":"USD","literal":true}` {
		t.Errorf("a record with another key: JSON = %s", b)
	}
	partial, _ := eg.With("currency", json.RawMessage(`{"EUR": {"iso_4217_code": "EUR"}, "USD": {"iso_4217_code": "USD"}}`))
	if b, _ := json.Marshal(partial.CurrencyIn("usd")); string(b) != `{"iso_4217_code":"USD"}` {
		t.Errorf("a record that leaves fields out: JSON = %s", b)
	}
	if b, _ := json.Marshal(partial.Currency()); string(b) != `{"iso_4217_code":"EUR"}` {
		t.Errorf("the first of two: JSON = %s", b)
	}

	// The code is the one inside the record, and a record of the four fields is still a value.
	renamed, _ := eg.With("currency.XXX", json.RawMessage(`{"iso_4217_code": "EGP", "iso_4217_numeric": 818, "iso_4217_name": "Egyptian Pound", "iso_4217_minor_unit": 2}`))
	if c := renamed.CurrencyIn("xxx"); c.Code() != "EGP" || c != eg.Currency() {
		t.Errorf("a record under another key: %q, equal to EGP: %v", c.Code(), c == eg.Currency())
	}
	// A record of the usual shape is the same value wherever it was read.
	if all := countries.All(); !slices.ContainsFunc(all, func(c countries.Country) bool { return c.Alpha2() == "EG" && c.Currency() == eg.Currency() }) {
		t.Error("Egypt's currency differs between its own file and the long list")
	}

	// The short list keeps the code as a scalar, where PHP's getter throws.
	scalar, _ := eg.With("currency", "EGP")
	if b, _ := json.Marshal(scalar.Currency()); string(b) != `{"iso_4217_code":"EGP"}` {
		t.Errorf("a scalar currency: JSON = %s", b)
	}
}

// VAT rates marshal to the record as PHP's getVatRates() returns it: integers and floats as the
// data has them.
func TestVATRatesKeepTheRecord(t *testing.T) {
	for code, want := range map[string]string{
		"at": `{"standard":20,"reduced":[10],"super_reduced":null,"parking":12}`,
		"fr": `{"standard":20,"reduced":[5.5,10],"super_reduced":2.1,"parking":null}`,
	} {
		c, err := countries.Lookup(code)
		if err != nil {
			t.Fatal(err)
		}
		if b, _ := json.Marshal(c.Extra().VATRates()); string(b) != want {
			t.Errorf("%s VAT JSON = %s, want %s", code, b, want)
		}
	}
}

// PHP's getters read whatever the record holds, also in shapes the shipped data never uses: a
// currency list, a calling code in an associative array, and the literal keys an empty code leaves
// in their path.
func TestGettersReadTheShapesTheDataNeverUses(t *testing.T) {
	eg := egypt(t)
	list, err := eg.With("currency", json.RawMessage(`[{"iso_4217_code": "USD"}, {"iso_4217_code": "EUR"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if c := list.Currency(); c.Code() != "USD" {
		t.Errorf("the first of a currency list: %q", c.Code())
	}
	if keys := list.Currencies().Keys(); !slices.Equal(keys, []string{"0", "1"}) {
		t.Errorf("the keys of a currency list: %v", keys)
	}
	assoc, _ := eg.With("dialling", json.RawMessage(`{"calling_code": {"main": "211"}}`))
	if assoc.Dialling().CallingCode() != "211" {
		t.Errorf("the first of an associative calling_code map: %q", assoc.Dialling().CallingCode())
	}
	legacy, _ := eg.With("dialling", nil)
	legacy, _ = legacy.With("calling_code", map[string]any{"first": "20"})
	if legacy.Dialling().CallingCode() != "20" {
		t.Errorf("the first of the short list's legacy map: %q", legacy.Dialling().CallingCode())
	}

	literal, _ := eg.With("name.native..common", "literal-empty")
	if literal.NativeName() != "literal-empty" || literal.NativeNameIn("ara") != eg.NativeNameIn("ara") {
		t.Errorf("a literal name.native..common key: NativeName %q, NativeNameIn(ara) %q", literal.NativeName(), literal.NativeNameIn("ara"))
	}
	language, _ := eg.With("languages.", "LITERAL")
	if language.Language() != "LITERAL" || language.LanguageIn("ara") != eg.LanguageIn("ara") || language.LanguageIn("deu") != eg.LanguageIn("deu") {
		t.Errorf("a literal languages. key: Language %q, LanguageIn(ara) %q, LanguageIn(deu) %q; want the literal, then the first language twice, as PHP falls back", language.Language(), language.LanguageIn("ara"), language.LanguageIn("deu"))
	}
	// A code PHP reads as false leaves the path with an empty segment, so the literal is found.
	if empty, zero := language.LanguageIn(""), language.LanguageIn("0"); empty != "LITERAL" || zero != "LITERAL" {
		t.Errorf("LanguageIn(\"\") = %q, LanguageIn(\"0\") = %q beside a literal languages. key; want the literal twice, as PHP finds it", empty, zero)
	}
	currency, _ := eg.With("currency.", json.RawMessage(`{"iso_4217_code": "XXX"}`))
	if currency.Currency().Code() != "XXX" || currency.CurrencyIn("0").Code() != "XXX" {
		t.Errorf("a literal currency. key: %q, and for the code \"0\": %q", currency.Currency().Code(), currency.CurrencyIn("0").Code())
	}
	if c := currency.CurrencyIn("chf"); c.Code() != "EGP" {
		t.Errorf("CurrencyIn(chf) with a literal currency. key: %q, want the first currency, as PHP falls back", c.Code())
	}
	// PHP's untyped getters return such a value as it is; the port's typed ones give their zero value.
	shaped, _ := eg.With("geo.postal_code", "yes")
	shaped, _ = shaped.With("geo.landlocked", 1)
	shaped, _ = shaped.With("extra.eu_member", 17)
	shaped, _ = shaped.With("extra.ar5", 17)
	shaped, _ = shaped.With("extra.data_protection", map[string]any{"a": 1})
	if shaped.Geo().UsesPostalCode() != countries.Unknown || shaped.Geo().Landlocked() != countries.Unknown || shaped.Extra().EUMember() != countries.Unknown || shaped.Extra().AR5() != "" || shaped.Extra().DataProtection() != "" {
		t.Errorf("values of another type: UsesPostalCode %v, Landlocked %v, EUMember %v, AR5 %q, DataProtection %q; PHP answers yes, 1, 17, 17 and the map", shaped.Geo().UsesPostalCode(), shaped.Geo().Landlocked(), shaped.Extra().EUMember(), shaped.Extra().AR5(), shaped.Extra().DataProtection())
	}
	// A list the application set stays, keyed by its index, and each element is read as the getter's
	// type. PHP returns ["test", 42] from getCurrencies() and ["first", 42] from getLanguages().
	currencies, _ := eg.With("currency", []any{"test", int64(42)})
	if b, _ := json.Marshal(currencies.Currencies()); string(b) != `[{"iso_4217_code":"0"},{"iso_4217_code":"1"}]` {
		t.Errorf("Currencies of a list of a text and a number: %s", b)
	}
	languages, _ := eg.With("languages", []any{"first", int64(42)})
	if b, _ := json.Marshal(languages.Languages()); string(b) != `["first",""]` {
		t.Errorf("Languages of a list of a text and a number: %s", b)
	}
	if tlds, _ := eg.With("tld", []any{"eg", int64(1)}); !slices.Equal(tlds.TLDs(), []string{"eg"}) {
		t.Errorf("TLDs of a list with a number in it: %v, want the text alone", tlds.TLDs())
	}
}

// PHP's getCurrency() returns the first element of whatever array the attribute holds, and null for
// an empty one. The JSON is that element as it is, a list included.
func TestCurrencyOfWhatAnApplicationSet(t *testing.T) {
	eg := egypt(t)
	for _, c := range []struct {
		key, want string
		value     any
	}{
		{"currency", `null`, map[string]any{}},
		{"currency", `null`, []any{}},
		{"currency", `{"iso_4217_code":"USD"}`, []any{map[string]any{"iso_4217_code": "USD"}}},
		{"currency", `{"iso_4217_code":"XOF"}`, json.RawMessage(`{"first": {"iso_4217_code": "XOF"}}`)},
		{"currency.", `[{"iso_4217_code":"EUR"},{"iso_4217_code":"USD"}]`, json.RawMessage(`[{"iso_4217_code": "EUR"}, {"iso_4217_code": "USD"}]`)},
		{"currency.", `{"x":1}`, json.RawMessage(`{"x": 1}`)},
	} {
		set, err := eg.With(c.key, c.value)
		if err != nil {
			t.Fatalf("With(%q): %v", c.key, err)
		}
		if b, _ := json.Marshal(set.Currency()); string(b) != c.want {
			t.Errorf("Currency() with %q = %s, want %s", c.key, b, c.want)
		}
	}
	// Country::get() finds the literal key before it walks the path, so a code the list does not
	// name falls back to the first currency, as for any unknown code.
	list, _ := eg.With("currency.", json.RawMessage(`[{"iso_4217_code": "EUR"}, {"iso_4217_code": "USD"}]`))
	if c := list.CurrencyIn("chf"); c != eg.Currency() || c.Code() != "EGP" {
		t.Errorf(`CurrencyIn("chf") with a literal currency. list = %q, want Egypt's own first currency, PHP's fallback`, c.Code())
	}
	one, _ := eg.With("currency", []any{map[string]any{"iso_4217_code": "USD"}})
	if keys := one.Currencies().Keys(); !slices.Equal(keys, []string{"0"}) {
		t.Errorf("the keys of one currency in a list: %v", keys)
	}

	// The record's own code is the code, an empty one too: PHP returns the record as it is.
	blank, _ := eg.With("currency.XXX", json.RawMessage(`{"iso_4217_code": "", "iso_4217_name": "Nothing", "iso_4217_numeric": 0, "iso_4217_minor_unit": 2}`))
	if c := blank.CurrencyIn("XXX"); c.Code() != "" || c.Name() != "Nothing" || c.Numeric() != 0 || c.MinorUnit() != 2 {
		t.Errorf("a record whose own code is empty: %q %q %d %d; want \"\", Nothing, 0, 2", c.Code(), c.Name(), c.Numeric(), c.MinorUnit())
	}
	if b, _ := json.Marshal(blank.CurrencyIn("xxx")); string(b) != `{"iso_4217_code":"","iso_4217_name":"Nothing","iso_4217_numeric":0,"iso_4217_minor_unit":2}` {
		t.Errorf("a record whose own code is empty: JSON %s", b)
	}
	empty, _ := eg.With("currency.", json.RawMessage(`{"iso_4217_code": ""}`))
	for code, want := range map[string]string{"": `{"iso_4217_code":""}`, "0": `{"iso_4217_code":""}`, "zzz": `{"iso_4217_code":"EGP","iso_4217_numeric":818,"iso_4217_name":"Egyptian Pound","iso_4217_minor_unit":2}`} {
		if b, _ := json.Marshal(empty.CurrencyIn(code)); string(b) != want {
			t.Errorf("CurrencyIn(%q) beside a literal currency. key with an empty code: %s, want %s", code, b, want)
		}
	}

	// The four usual fields are written where the record has them, and two reads of one currency
	// are one value.
	shuffled, _ := eg.With("currency.USD", json.RawMessage(`{"iso_4217_name": "Dollar", "iso_4217_minor_unit": 2, "iso_4217_code": "USD", "iso_4217_numeric": 840}`))
	if b, _ := json.Marshal(shuffled.CurrencyIn("usd")); string(b) != `{"iso_4217_name":"Dollar","iso_4217_minor_unit":2,"iso_4217_code":"USD","iso_4217_numeric":840}` {
		t.Errorf("a record the application set in another order: JSON %s", b)
	}
	first, _ := countries.LookupCurrency("EUR")
	second, _ := countries.LookupCurrency("EUR")
	var listed countries.Currency
	for _, c := range countries.Currencies() {
		if c.Code() == "EUR" {
			listed = c
		}
	}
	if first != second || first != listed {
		t.Errorf("the reads of EUR differ: %q, %q and the list's %q", first.Code(), second.Code(), listed.Code())
	}
	// The two numbers are written as the data holds them, whole on every architecture.
	big, _ := eg.With("currency.XXX", json.RawMessage(`{"iso_4217_code": "XXX", "iso_4217_name": "Big", "iso_4217_numeric": 4294967297, "iso_4217_minor_unit": 4294967299}`))
	if b, _ := json.Marshal(big.CurrencyIn("xxx")); string(b) != `{"iso_4217_code":"XXX","iso_4217_name":"Big","iso_4217_numeric":4294967297,"iso_4217_minor_unit":4294967299}` {
		t.Errorf("a record with numbers past 32 bits: JSON %s", b)
	}
}

// PHP indexes the translations with the code as given, and ksort() compares the keys as PHP
// compares values: "0" names the element the merge renumbered, integers exactly, and keys of one
// value keep their order. The expectations were read off PHP 8.5, on records set as its set()
// stores them, which the port's With refuses.
func TestTranslationsOfWhatAnApplicationSet(t *testing.T) {
	aq, err := countries.Lookup("aq")
	if err != nil {
		t.Fatal(err)
	}
	const languages = ",cym,deu,eng,fin,fra,hrv,ita,jpn,nld,por,rus,spa" // the country's translation file, sorted
	setNatives := func(t *testing.T, natives string) countries.Country {
		t.Helper()
		set, err := countries.SetUnchecked(aq, "name.native", json.RawMessage(natives))
		if err != nil {
			t.Fatalf("set(name.native %s): %v", natives, err)
		}
		return set
	}
	for natives, want := range map[string]string{
		`{"09007199254740992": {"common": "lower"}, "09007199254740993": {"common": "higher"}, "09007199254740991": {"common": "lowest"}}`: "09007199254740991,09007199254740992,09007199254740993",
		`{"9": {"common": "nine"}, "10": {"common": "ten"}, "1e1": {"common": "ten e"}}`:                                                   "0,1,1e1",
		`{"2": {"common": "two int"}, "2e0": {"common": "two float"}, "02": {"common": "padded"}}`:                                         "0,2e0,02",
	} {
		if keys := strings.Join(setNatives(t, natives).Translations().Keys(), ","); keys != want+languages {
			t.Errorf("native keys %s sort as %s, want %s%s", natives, keys, want, languages)
		}
	}
	// "2e0" equals 2 as a number, "1z" is a text next to it and a text next to "10e0", which equals
	// 2e0: the comparison is circular, and PHP's order is then its own sort's. The port holds the
	// same names and answers each one the same (countries.country.translations_circular_keys).
	for natives, names := range map[string]string{
		`{"2e0": {"common": "two"}, "1z": {"common": "one z"}, "10e0": {"common": "ten"}}`:    "2e0:two,1z:one z,10e0:ten",
		`{"1z": {"common": "one z"}, "2e0": {"common": "two"}, "10e0": {"common": "ten"}}`:    "2e0:two,1z:one z,10e0:ten",
		`{" 10": {"common": "spaced ten"}, "!": {"common": "bang"}, "10": {"common": "ten"}}`: " 10:spaced ten,!:bang,0:ten",
	} {
		var got []string
		setNatives(t, natives).Translations().All()(func(key string, translation countries.Translation) bool {
			if !strings.Contains(languages+",", ","+key+",") {
				got = append(got, key+":"+translation.Common())
			}
			return true
		})
		want := strings.Split(names, ",")
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("native keys %s give %v, want %v in any order", natives, got, want)
		}
	}
	zero, _ := countries.SetUnchecked(aq, "name.native", json.RawMessage(`{"0": {"common": "zero", "official": "zero"}}`))
	if zero.TranslationIn("0").Common() != "zero" || zero.Translation().Common() != "zero" {
		t.Errorf(`TranslationIn("0") = %q, Translation() = %q; want "zero" twice`, zero.TranslationIn("0").Common(), zero.Translation().Common())
	}
	empty, _ := countries.SetUnchecked(aq, "name.native", json.RawMessage(`{"fra": {"common": "", "official": ""}}`))
	if b, _ := json.Marshal(empty.TranslationIn("fra")); string(b) != `{"common":"","official":""}` {
		t.Errorf(`TranslationIn("fra") for a record of two empty names = %s, want the record itself`, b)
	}
	if b, _ := json.Marshal(empty.TranslationIn("zzz")); string(b) != `{"common":"Antarctica","official":"Antarctica"}` {
		t.Errorf(`TranslationIn("zzz") = %s, want the first language, PHP's fallback`, b)
	}
	// A record of two names keeps the order the application wrote them in, as PHP returns it.
	officialFirst, _ := aq.With("name.native", json.RawMessage(`{"deu": {"official": "B", "common": "A"}}`))
	want := `{"official":"B","common":"A"}`
	inLanguages, _ := officialFirst.Translations().Get("deu")
	inNatives, _ := officialFirst.NativeNames().Get("deu")
	for name, got := range map[string][]byte{
		"TranslationIn": mustJSON(t, officialFirst.TranslationIn("deu")),
		"Translations":  mustJSON(t, inLanguages),
		"NativeNames":   mustJSON(t, inNatives),
	} {
		if string(got) != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	if all := string(mustJSON(t, officialFirst.Translations())); !strings.Contains(all, want) {
		t.Errorf("Translations() lacks %s: %s", want, all)
	}
}

// PHP's getTranslation() is declared array and throws for a native name the application set to
// something that is not a record, where its getTranslations() and getNativeNames() return that
// value as it is. TranslationIn returns it as it holds it, with empty names; a language the
// application did not touch is as before.
func TestTranslationInKeepsANativeNameOfAnotherShape(t *testing.T) {
	aq, err := countries.Lookup("aq")
	if err != nil {
		t.Fatal(err)
	}
	set := modified(t, "aq", "name.native", map[string]any{
		"deu": map[string]any{"common": "German", "official": "German official"},
		"fra": "scalar",
		"xx":  false,
	})
	for lang, want := range map[string]string{
		"fra": `"scalar"`,
		"xx":  `false`,
		"deu": `{"common":"German","official":"German official"}`,
	} {
		if b, _ := json.Marshal(set.TranslationIn(lang)); string(b) != want {
			t.Errorf("TranslationIn(%s) = %s, want %s", lang, b, want)
		}
	}
	if untouched, _ := json.Marshal(aq.TranslationIn("nld")); set.TranslationIn("nld") != aq.TranslationIn("nld") {
		t.Errorf("TranslationIn(nld) = %s beside a native name of another shape; want %s, the shipped translation", func() string { b, _ := json.Marshal(set.TranslationIn("nld")); return string(b) }(), untouched)
	}
	if c := set.TranslationIn("fra"); c.Common() != "" || c.Official() != "" || c.IsZero() {
		t.Errorf("TranslationIn(fra) gives Common %q, Official %q, zero %v; want empty names for a value that is present", c.Common(), c.Official(), c.IsZero())
	}
	if b, _ := json.Marshal(set.NativeNames()); string(b) != `{"deu":{"common":"German","official":"German official"},"fra":"scalar","xx":false}` {
		t.Errorf("NativeNames() = %s, want the three entries as they are, as PHP returns them", b)
	}
	named, ok := set.Translations().Get("fra")
	if b, _ := json.Marshal(named); !ok || string(b) != `"scalar"` {
		t.Errorf("Translations()[fra] = %s, %v; want the scalar, as PHP's getTranslations()['fra'] holds it", b, ok)
	}
}

// The maps the getters return are built in time proportional to the record. An application may set
// an attribute of any width, and each of its keys must cost as much as the first.
func TestWideAttributesStayFast(t *testing.T) {
	eg := egypt(t)
	const width = 1 << 16
	values := map[string]any{}
	for i := range width {
		values[fmt.Sprintf("k%06d", i)] = map[string]any{"common": "name", "official": "name"}
	}
	narrow := eg.Translations().Len()
	start := time.Now()
	wide, err := countries.SetUnchecked(eg, "name.native", values)
	if err != nil {
		t.Fatal(err)
	}
	if wide, err = wide.With("languages", values); err != nil {
		t.Fatal(err)
	}
	// Every native name is a language, next to the country's translation file.
	if got := wide.Translations().Len(); got < width || got > width+narrow {
		t.Errorf("Translations() holds %d languages, want %d plus some of the %d it had", got, width, narrow)
	}
	if got := wide.Languages().Len(); got != width {
		t.Errorf("Languages() holds %d languages, want %d", got, width)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("two attributes of %d keys took %s: the maps are built by scanning the keys added so far", width, elapsed)
	}
}

// New refuses a code that is not a string, where PHP's untyped getters pass it through and the
// country fails later; a string getter given a number answers "", where PHP's getter throws.
func TestRecordsPHPCannotBuildAreRefused(t *testing.T) {
	attrs := egypt(t).Attributes()
	attrs["iso_3166_1_alpha2"] = 123
	if _, err := countries.New(attrs); !errors.Is(err, countries.ErrMissingAttributes) {
		t.Errorf("New with alpha-2 123: %v, want ErrMissingAttributes", err)
	}
	if _, err := egypt(t).With("iso_3166_1_alpha2", 123); !errors.Is(err, countries.ErrMissingAttributes) {
		t.Errorf("With alpha-2 123: %v, want ErrMissingAttributes", err)
	}
	set, err := egypt(t).With("iso_3166_1_numeric", 123)
	if err != nil {
		t.Fatal(err)
	}
	if set.NumericCode() != "" {
		t.Errorf("NumericCode() with 123 = %q, want \"\"", set.NumericCode())
	}
}

// PHP builds a file path from the code it is given, so a code such as "../translations/eg" reads
// another file, and "../../../../../composer" the application's composer.json. The port looks
// every code up in its fixed tables first and names no file from input: such a code is not found,
// everywhere.
func TestTraversalInputsAreNotFound(t *testing.T) {
	for _, code := range []string{
		"../translations/eg", "../../../../../../composer", "../../composer.json", "..", ".", "/", "eg/..",
		"eg.json", "longlist", "shortlist", "data/longlist", "EG/../../../etc/passwd", "e\x00g", "%2e%2e%2feg",
		`..\eg`, "e/../eg", "translations/eg", "/eg", "eg/", "eg/../..", "./eg", "eg.", ".eg", "e.g", "EG ", " EG",
	} {
		if countries.Valid(code) {
			t.Errorf("Valid(%q)", code)
		}
		if c, err := countries.Lookup(code); !errors.Is(err, countries.ErrInvalidCountry) || !c.IsZero() {
			t.Errorf("Lookup(%q) = %q, %v; want ErrInvalidCountry and the zero value", code, c.Alpha2(), err)
		}
		if _, err := countries.LookupCurrency(code); !errors.Is(err, countries.ErrInvalidCurrency) {
			t.Errorf("LookupCurrency(%q): %v, want ErrInvalidCurrency", code, err)
		}
		for name, load := range map[string]func(string) error{
			"flags.SVG":        func(code string) error { _, err := flags.SVG(code); return err },
			"geojson.Lookup":   func(code string) error { _, err := geojson.Lookup(code); return err },
			"divisions.Lookup": func(code string) error { _, err := divisions.Lookup(code); return err },
		} {
			if err := load(code); !errors.Is(err, countries.ErrInvalidCountry) {
				t.Errorf("%s(%q): %v, want ErrInvalidCountry", name, code, err)
			}
		}
	}
	// A record an application built itself finds its translation file by its code. PHP reads the
	// file that path names; the port reads the code's own file, and none for a code it does not
	// hold, which leaves the record's own native names and the English names.
	eg := egypt(t)
	for code, want := range map[string][]string{
		"../../../../../../composer": {"ara", "eng"},
		"longlist":                   {"ara", "eng"},
		"eg/../longlist":             {"ara", "eng"},
		"EG":                         eg.Translations().Keys(),
	} {
		set, err := eg.With("iso_3166_1_alpha2", code)
		if err != nil {
			t.Fatalf("With the code %q: %v", code, err)
		}
		if keys := set.Translations().Keys(); !slices.Equal(keys, want) {
			t.Errorf("a record with the code %q has the translations %v, want %v", code, keys, want)
		}
	}
}

// Where reads a JSON object whose keys are 0 to n-1, and a Go map with the same keys, as the list
// PHP's json_decode makes of it; it refuses a path past its limits before it splits it, a number
// beyond a double, and a value that is not JSON data.
func TestWhereReadsJSONAsPHPDecodesIt(t *testing.T) {
	got, err := countries.Where("dialling.calling_code", "===", json.RawMessage(`{"0":"20"}`))
	if err != nil || len(got) != 1 || got[0].Alpha2() != "EG" {
		t.Errorf(`Where === {"0":"20"}: %d countries %v, %v; want Egypt`, len(got), got, err)
	}
	if got, err := countries.Where("dialling.calling_code", "===", map[string]any{"0": "20"}); err != nil || len(got) != 1 || got[0].Alpha2() != "EG" {
		t.Errorf(`Where === map{"0": "20"}: %d countries %v, %v; want Egypt`, len(got), got, err)
	}
	if got, err := countries.Where("dialling.calling_code", "===", map[string]any{"00": "20"}); err != nil || len(got) != 0 {
		t.Errorf(`Where === map{"00": "20"}: %d countries %v, %v; want none: "00" is not the key 0`, len(got), got, err)
	}
	if _, err := countries.Where("geo.area", ">", json.RawMessage(`1e309`)); !errors.Is(err, countries.ErrInvalidValue) {
		t.Errorf("a number beyond a double: %v, want ErrInvalidValue", err)
	}
	if _, err := countries.Where(strings.Repeat("a", 513), "=", 1); !errors.Is(err, countries.ErrInvalidPath) {
		t.Errorf("a 513-byte path: %v, want ErrInvalidPath", err)
	}
	if _, err := countries.Where(strings.TrimSuffix(strings.Repeat("a.", 33), "."), "=", 1); !errors.Is(err, countries.ErrInvalidPath) {
		t.Errorf("a path of 33 segments: %v, want ErrInvalidPath", err)
	}
	// The limits count the dotted path, whichever of Where and WherePath receives it, and an error
	// does not repeat a long operator in full.
	if _, err := countries.WherePath([]string{strings.Repeat("a", 300), strings.Repeat("b", 300)}, "=", 1); !errors.Is(err, countries.ErrInvalidPath) {
		t.Errorf("a path of two segments of 300 bytes: %v, want ErrInvalidPath", err)
	}
	_, err = countries.Where("capital", strings.Repeat("L", 100), 1)
	if !errors.Is(err, countries.ErrInvalidOperator) || len(err.Error()) > 70 {
		t.Errorf("an operator of 100 bytes: %v, want a clipped ErrInvalidOperator", err)
	}
	// A path past the limit is refused before it is split: one megabyte costs about a hundred bytes.
	// The measure is bytes: a slice for a million segments is one allocation, which a count misses.
	long := strings.Repeat("a.", 1<<19)
	if bytes := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_, _ = countries.Where(long, "=", 1)
		}
	}).AllocedBytesPerOp(); bytes > 1024 {
		t.Errorf("Where with a path of one megabyte allocates %d bytes per call: it splits the path before it refuses it", bytes)
	}
}

// A json.Number is a JSON number literal, read as the decoder reads one: an integer literal is an
// integer, so strict equality holds with the record's integer, and only JSON's grammar is
// accepted, where Go's parsers also read a plus, a leading zero, underscores, NaN and Inf.
func TestJSONNumbersPassTheJSONGrammar(t *testing.T) {
	eg := egypt(t)
	for _, literal := range []string{"+1", "01", "1_000", "0x1p0", "NaN", "Inf", "-Inf", "1e309", ""} {
		if _, err := eg.With("geo.area", json.Number(literal)); !errors.Is(err, countries.ErrInvalidValue) {
			t.Errorf("With(geo.area, json.Number(%q)): %v, want ErrInvalidValue", literal, err)
		}
		attrs := eg.Attributes()
		attrs["geo.area"] = json.Number(literal)
		if _, err := countries.New(attrs); !errors.Is(err, countries.ErrInvalidValue) {
			t.Errorf("New with json.Number(%q): %v, want ErrInvalidValue", literal, err)
		}
		if _, err := countries.Where("geo.area", "=", json.Number(literal)); !errors.Is(err, countries.ErrInvalidValue) {
			t.Errorf("Where with json.Number(%q): %v, want ErrInvalidValue", literal, err)
		}
	}
	for _, literal := range []string{"1002450", "1002450.0", "1.00245e6"} {
		operator := "=="
		if literal != "1002450" {
			operator = "="
		}
		if got, err := countries.Where("geo.area", operator, json.Number(literal)); err != nil || len(got) != 1 || got[0].Alpha2() != "EG" {
			t.Errorf("Where %s json.Number(%q): %d countries, %v; want Egypt", operator, literal, len(got), err)
		}
	}
	set, err := eg.With("geo.area", json.Number("1002450"))
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := set.Get("geo.area"); v != int64(1002450) {
		t.Errorf("With kept json.Number as %T %v, want int64 1002450", v, v)
	}
	if _, err := json.Marshal(set); err != nil {
		t.Errorf("a country set with a json.Number does not marshal: %v", err)
	}
}

// Where reads its value once for all 250 records, however long it is and wherever it sits: a
// number against numbers or against texts, a text against either, and an element of a list.
func TestWhereReadsItsValueOnce(t *testing.T) {
	big := strings.Repeat("9", 4096)
	text := big + "x"
	for _, c := range []struct {
		name, path, operator string
		value                any
		limit                int64
	}{
		{"a number against numbers", "geo.area", ">", big, 8192},
		{"a number against texts", "iso_3166_1_numeric", "=", big, 8192},
		{"a text against texts", "capital", "=", text, 1024},
		{"a text against numbers", "geo.area", ">", text, 1024},
		{"a list of a number", "dialling.calling_code", ">", []any{big}, 8192},
		{"a list of a text", "dialling.calling_code", ">", []any{text}, 4096},
	} {
		value, path, operator := c.value, c.path, c.operator
		if bytes := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				_, _ = countries.Where(path, operator, value)
			}
		}).AllocedBytesPerOp(); bytes > c.limit {
			t.Errorf("%s: Where allocates %d bytes per call, want at most %d: it reads the value again for every record", c.name, bytes, c.limit)
		}
	}
}

// A direct call of UnmarshalJSON follows JSON's grammar for the null it accepts: the four blanks
// JSON allows, and not the wider set Go's TrimSpace takes.
func TestUnmarshalJSONAcceptsJSONBlanksAlone(t *testing.T) {
	var c countries.Country
	if err := c.UnmarshalJSON([]byte("\tnull\r\n")); err != nil || !c.IsZero() {
		t.Errorf("UnmarshalJSON of a null between JSON blanks: %v, zero %v", err, c.IsZero())
	}
	if err := c.UnmarshalJSON([]byte("\x0bnull")); err == nil || !errors.Is(err, countries.ErrInvalidValue) {
		t.Errorf("UnmarshalJSON of a null behind a vertical tab: %v, want ErrInvalidValue, as encoding/json rejects it", err)
	}
}
