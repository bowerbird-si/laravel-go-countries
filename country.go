package countries

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// record is a country's attribute tree. It never changes once it is built, so Country values can
// share one from any goroutine. The translations are the one derived value, cached on first use.
type record struct {
	attrs        *attr.Object
	translations atomic.Pointer[Map[Translation]]
}

// Country is one country's data, as PHP's Country object holds one record. The zero value is an
// absent country: IsZero reports true and every getter returns what a country without the value
// returns.
//
// Getters return zero values when the data has none: "" for a string, 0 for a number, nil for a
// slice and a zero struct for Currency, VATRates and Translation. Get tells a value that is absent
// from one that is present but empty.
//
// A Country never changes: With returns a copy. Compare countries by Alpha2; Country values are
// not comparable, because Lookup and All hold separate records of the same country.
type Country struct {
	rec *record
	_   [0]func()
}

// IsZero reports whether c is the zero value and so holds no country. Go-only: PHP has no such
// method.
func (c Country) IsZero() bool { return c.rec == nil }

// String returns the common name, or an empty string for the zero value. Go-only: PHP has no such
// method.
func (c Country) String() string { return c.Name() }

// Alpha2 returns the ISO 3166-1 alpha-2 code as the data stores it, such as "NL". PHP: getIsoAlpha2().
func (c Country) Alpha2() string { return c.text("iso_3166_1_alpha2") }

// Alpha3 returns the ISO 3166-1 alpha-3 code, such as "NLD". PHP: getIsoAlpha3().
func (c Country) Alpha3() string { return c.text("iso_3166_1_alpha3") }

// NumericCode returns the ISO 3166-1 numeric code as a string, such as "528". PHP: getIsoNumeric(),
// which throws a TypeError where the data holds a number; here that gives "".
func (c Country) NumericCode() string { return c.text("iso_3166_1_numeric") }

// Name returns the common English name. PHP: getName().
func (c Country) Name() string { return c.nestedOrFlat("name.common", "name") }

// OfficialName returns the official English name. PHP: getOfficialName().
func (c Country) OfficialName() string { return c.nestedOrFlat("name.official", "official_name") }

// nestedOrFlat is PHP's get($nested) ?: get($flat): the nested name of a full record, or else the
// flat one of the short list.
func (c Country) nestedOrFlat(nested, flat string) string {
	if v, ok := c.found(nested); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return asString(c.raw(flat))
}

// NativeName returns the common name in the country's first native language. PHP: getNativeName().
func (c Country) NativeName() string { return c.nativeName("common", "native_name", "") }

// NativeNameIn returns the common name in the country's own language written in lang, an ISO
// 639-3 code such as "nld". The code is compared without regard to case, and when it is not a
// native language of the country the name of the first native language is returned, as PHP does.
// PHP: getNativeName($languageCode). For an exact lookup, use NativeNames().Get.
func (c Country) NativeNameIn(lang string) string { return c.nativeName("common", "native_name", lang) }

// NativeOfficialName returns the official name in the country's first native language. PHP:
// getNativeOfficialName().
func (c Country) NativeOfficialName() string {
	return c.nativeName("official", "native_official_name", "")
}

// NativeOfficialNameIn returns the official name in the country's own language written in lang,
// chosen as NativeNameIn chooses it. PHP: getNativeOfficialName($languageCode).
func (c Country) NativeOfficialNameIn(lang string) string {
	return c.nativeName("official", "native_official_name", lang)
}

// nativeName is PHP's getNativeName($languageCode): get("name.native.{$lang}.{$field}"), with the
// code in lower case or empty, ?? current(name.native)[field] ?? get($flat).
func (c Country) nativeName(field, flat, lang string) string {
	// PHP: $languageCode ? mb_strtolower($languageCode) : null, which leaves the path with an empty
	// segment, such as "name.native..common": get() finds a literal key spelled that way and otherwise
	// nothing. A null the path reaches falls through too, as PHP's ?? does.
	key := "name.native.." + field
	if phpcmp.Truthy(lang) {
		key = "name.native." + codetable.Lower(lang) + "." + field
	}
	if v, ok := c.found(key); ok && v != nil {
		return asString(v)
	}
	if natives, ok := c.found("name.native"); ok {
		if first, ok := attr.First(natives); ok {
			if v, ok := attr.Has(first, field); ok && v != nil {
				return asString(v)
			}
		}
	}
	return asString(c.raw(flat))
}

// NativeNames returns the names in the country's own languages, by ISO 639-3 code in the data's
// order; the first is the one NativeNameIn falls back to. PHP: getNativeNames().
func (c Country) NativeNames() Map[Translation] { return translationMap(c.raw("name.native")) }

// Demonym returns the name of the residents, such as "Egyptian". PHP: getDemonym().
func (c Country) Demonym() string { return c.text("demonym") }

// Capital returns the capital city. PHP: getCapital().
func (c Country) Capital() string { return c.text("capital") }

// AltSpellings returns other spellings of the country's name. PHP: getAltSpellings().
func (c Country) AltSpellings() []string { return attr.Strings(c.raw("alt_spellings")) }

// Emoji returns the flag emoji, such as "🇪🇬". PHP: getEmoji().
func (c Country) Emoji() string {
	if v, ok := c.found("extra.emoji"); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return asString(c.raw("emoji"))
}

// TLD returns the first country-code top-level domain, such as ".eg". PHP: getTld().
func (c Country) TLD() string {
	if v, ok := attr.First(c.array("tld")); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return ""
}

// TLDs returns every country-code top-level domain. PHP: getTlds().
func (c Country) TLDs() []string { return attr.Strings(c.raw("tld")) }

// Language returns the name in English of the country's first official language. PHP:
// getLanguage(), whose empty code leaves the path "languages.", where get() finds a literal key.
func (c Country) Language() string {
	if v, ok := c.found("languages."); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return c.firstLanguage()
}

// firstLanguage is PHP's current(get('languages', [])) ?: null, the fallback of the lookups by code.
func (c Country) firstLanguage() string {
	if v, ok := attr.First(c.array("languages")); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return ""
}

// LanguageIn returns the name in English of the official language whose ISO 639-3 code is code,
// such as "fra". The code is compared without regard to case, and when it is not an official
// language of the country the first official language is returned, as PHP does. A code PHP reads
// as false, "" or "0", leaves the path "languages.", so the literal key Language() reads is found
// first, as it is there. PHP: getLanguage($languageCode), whose fallback is that first language.
// For an exact lookup, use Languages().Get.
func (c Country) LanguageIn(code string) string {
	// PHP: get("languages.{$languageCode}") ?: current(get('languages', [])) ?: null, with the code
	// in lower case or, when PHP reads it as false, empty.
	path := "languages."
	if phpcmp.Truthy(code) {
		path += codetable.Lower(code)
	}
	if v, ok := c.found(path); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return c.firstLanguage()
}

// Languages returns the official languages by ISO 639-3 code, in the data's order. PHP: getLanguages().
func (c Country) Languages() Map[string] { return stringMap(c.raw("languages")) }

// Translations returns the country's common and official names by language code, ordered as PHP's
// ksort() orders the keys: numbers by value, integer keys and numeric strings alike, then the other
// keys as text. The values are the upstream translation file, overridden by the native names,
// overridden by the English names. PHP: getTranslations().
//
// The merge follows PHP's array_merge() also for native names the application set with integer
// keys: those are numbered from 0 in order of appearance and sort before the rest. Keys whose
// comparison is no consistent order, such as " 10", "!" and 10, keep the port's own order, where
// PHP's comes from its sort algorithm. PHP throws a TypeError when name.native holds something that
// is not an array; the port then gives no translations.
func (c Country) Translations() Map[Translation] {
	if c.rec == nil {
		return Map[Translation]{}
	}
	if cached := c.rec.translations.Load(); cached != nil {
		return *cached
	}
	natives := c.raw("name.native")
	if natives != nil && !attr.IsArray(natives) {
		return Map[Translation]{}
	}
	merged := &phpArray{}
	// The file is named after the code, as PHP names it: the code's own spelling in the fixed
	// table, never the record's, which an application may have set to anything. A record whose code
	// is not in the table has no translation file.
	if i, ok := codetable.CountryIndex(c.Alpha2()); ok {
		if data, err := translationFiles.Open(codetable.Countries[i] + ".json"); err == nil {
			if file, err := attr.ParseValue(data); err == nil {
				merged.merge(file)
			}
		}
	}
	merged.merge(natives)
	english := attr.New()
	english.Set("common", c.Name())
	english.Set("official", c.OfficialName())
	names := attr.New()
	names.Set("eng", english)
	merged.merge(names)
	sorted := merged.sorted()
	c.rec.translations.Store(&sorted)
	return sorted
}

// Translation returns the names in the first language of Translations. PHP: getTranslation().
func (c Country) Translation() Translation { return c.TranslationIn("") }

// TranslationIn returns the names in the language whose ISO 639-3 code is lang, spelled exactly as
// in the data ("eng", not "ENG"), or those of the first language in sorted order when lang is
// empty, holds no translation or holds a null one. PHP: getTranslation($languageCode), which
// compares the code case-sensitively as well. For an exact lookup, use Translations().Get.
func (c Country) TranslationIn(lang string) Translation {
	all := c.Translations()
	// PHP indexes the array with the code as given: "0" is the integer key 0, and "" finds nothing.
	if lang != "" {
		if t, ok := all.Get(lang); ok && !t.IsZero() {
			return t
		}
	}
	_, t, _ := all.First()
	return t
}

// Currency returns the country's first currency. PHP: getCurrency().
//
// On a country from the short list the result has the code alone, where PHP throws a TypeError.
func (c Country) Currency() Currency { return c.currency("") }

// CurrencyIn returns the currency whose ISO 4217 code is code, such as "USD", compared without
// regard to case, or else the country's first currency when code is empty or is not one of the
// country's, as PHP does. PHP: getCurrency($currency). For an exact lookup, use Currencies().Get.
func (c Country) CurrencyIn(code string) Currency { return c.currency(code) }

func (c Country) currency(code string) Currency {
	// PHP: get("currency.{$currency}") ?: current(get('currency', [])) ?: null, with the code in upper
	// case or empty, which leaves the path "currency.", where get() finds a literal key.
	if phpcmp.Truthy(code) {
		code = codetable.Upper(code)
		if v, ok := c.found("currency." + code); ok && phpcmp.Truthy(v) {
			return currencyFrom(code, v)
		}
	} else if v, ok := c.found("currency."); ok && phpcmp.Truthy(v) {
		return currencyFrom("", v)
	}
	// current() takes the first element of whatever array the attribute holds. The short list's scalar
	// throws a TypeError there; here it is the code.
	if first, ok := attr.First(c.array("currency")); ok && phpcmp.Truthy(first) {
		return currencyFrom("", first)
	}
	if scalar, ok := c.raw("currency").(string); ok && scalar != "" {
		return currencyFrom(scalar, nil)
	}
	return Currency{}
}

// Currencies returns the country's currencies by code, in the data's order. PHP: getCurrencies().
//
// On a country from the short list the result holds the one currency by its code alone, where PHP's
// getCurrencies(), declared `?array`, throws a TypeError for the scalar.
func (c Country) Currencies() Map[Currency] {
	var m Map[Currency]
	switch v := c.raw("currency").(type) {
	case []any, *attr.Object:
		m.read(v)
		attr.Each(v, func(key string, value any) bool {
			m.set(key, currencyFrom(key, value))
			return true
		})
	case string:
		if v != "" {
			m.set(v, currencyFrom(v, nil))
		}
	}
	return m
}

// Geo groups the geographic getters under one value. Go-only: PHP has one getter per field, and
// each method here names its PHP getter.
func (c Country) Geo() Geo { return Geo{c: c} }

// Dialling groups the telephone dialling getters. Go-only: PHP has one getter per field, and each
// method here names its PHP getter. The name keeps the upstream's British spelling, which the data
// key dialling uses as well.
func (c Country) Dialling() Dialling { return Dialling{c: c} }

// Extra groups the getters of the codes and classifications that are neither geography nor
// dialling. Go-only: PHP has one getter per field, and each method here names its PHP getter.
func (c Country) Extra() Extra { return Extra{c: c} }

// Get returns the attribute at the dotted path key as a fresh copy in plain Go values, and whether
// it exists. PHP: get($key).
//
// A key that was set literally and contains dots comes first, so after With("geo.area", 1) the
// attribute at "geo.area" is that value and no longer the area. A key that is missing, or that is
// set to null, gives (nil, false); a null reached through the path gives (nil, true).
func (c Country) Get(key string) (any, bool) {
	v, ok := c.found(key)
	if !ok {
		return nil, false
	}
	return attr.ToGo(v), true
}

// found is PHP's Country::get($key) with its default reported as ok == false. The path is walked a
// segment at a time and never split, so a path that is not there costs no more than its reading,
// however long it is.
func (c Country) found(key string) (any, bool) {
	if c.rec == nil {
		return nil, false
	}
	if v, ok := c.rec.attrs.Get(key); ok {
		return v, v != nil
	}
	var target any = c.rec.attrs
	for rest := key; ; {
		segment, next := rest, ""
		if i := strings.IndexByte(rest, '.'); i >= 0 {
			segment, next = rest[:i], rest[i+1:]
		}
		v, ok := attr.Has(target, segment)
		if !ok {
			return nil, false
		}
		target = v
		if segment == rest {
			return target, true
		}
		rest = next
	}
}

// raw is PHP's Country::get($key) with the default null.
func (c Country) raw(key string) any {
	v, _ := c.found(key)
	return v
}

// text is a PHP getter declared as ?string: the string, or "" when the data holds null, nothing,
// or another type, for which PHP throws a TypeError.
func (c Country) text(key string) string { return asString(c.raw(key)) }

// array is PHP's get($key, []) where the result goes to current(): the value when it is a list or
// an associative array, and nil otherwise. PHP throws a TypeError for a scalar there; the port
// treats it as absent.
func (c Country) array(key string) any {
	v, _ := c.found(key)
	if !attr.IsArray(v) {
		return nil
	}
	return v
}

// With returns a copy of c with value stored under key. The key is taken literally, as PHP's set()
// stores it: "geo" replaces the whole geographic data, and "geo.area" adds an attribute named
// "geo.area" that Get and the getters read before the area inside "geo", so Geo().Area() follows it.
// PHP: set($key, $value), which changes the object in place.
//
// The copy must pass the check New makes, or the result is ErrMissingAttributes. A value that is
// not JSON data gives ErrInvalidValue.
//
// Each call copies the entire top-level record. Adding many keys in successive calls takes
// quadratic work. Use New with all the attributes to build the record in one pass.
func (c Country) With(key string, value any) (Country, error) {
	v, err := attr.FromGo(value)
	if err != nil {
		return Country{}, invalidValue(err)
	}
	attrs := attr.New()
	if c.rec != nil {
		attrs = c.rec.attrs.Clone()
	}
	attrs.Set(key, v)
	r, err := newRecord(attrs)
	if err != nil {
		return Country{}, err
	}
	return Country{rec: r}, nil
}

// Attributes returns every attribute as a fresh copy in plain Go values, in the shapes of the
// upstream JSON. PHP: getAttributes(), and get(null). The zero value gives nil.
func (c Country) Attributes() map[string]any {
	if c.rec == nil {
		return nil
	}
	return attr.ToGo(c.rec.attrs).(map[string]any)
}

// MarshalJSON writes the attributes as a JSON object whose keys keep the upstream order. The zero
// value writes null. Go-only: encoding/json calls it.
func (c Country) MarshalJSON() ([]byte, error) {
	if c.rec == nil {
		return []byte("null"), nil
	}
	return attr.Marshal(c.rec.attrs)
}

// UnmarshalJSON replaces c with the country in data, which must hold the six mandatory attributes
// as PHP's constructor requires. A JSON null makes c the zero value. On an error c is unchanged.
// Go-only: encoding/json calls it.
//
// The parser's limit on the document comes first. encoding/json scans the enclosing document before
// it calls this method, so a limit on a whole request belongs where the request arrives.
func (c *Country) UnmarshalJSON(data []byte) error {
	if len(data) > attr.MaxInput {
		return invalidValue(attr.ErrTooLarge)
	}
	if string(jsonBlanks(data)) == "null" {
		*c = Country{}
		return nil
	}
	attrs, err := attr.Parse(data)
	if err != nil {
		return invalidValue(err)
	}
	r, err := newRecord(attrs)
	if err != nil {
		return err
	}
	*c = Country{rec: r}
	return nil
}

// jsonBlanks returns data without the four blanks JSON allows around a value. Go's TrimSpace would
// take a vertical tab or a form feed too, which encoding/json rejects before it gets here.
func jsonBlanks(data []byte) []byte {
	for len(data) > 0 && isJSONBlank(data[0]) {
		data = data[1:]
	}
	for len(data) > 0 && isJSONBlank(data[len(data)-1]) {
		data = data[:len(data)-1]
	}
	return data
}

func isJSONBlank(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }

// validate is the check PHP's constructor makes: the six mandatory getters must each return
// something empty() is false for, that is not null, false, 0, "", "0" or an empty array. The port
// takes a string for each, since the getters promise strings.
func (r *record) validate() error {
	c := Country{rec: r}
	for _, value := range [6]string{c.Name(), c.OfficialName(), c.NativeName(), c.NativeOfficialName(), c.Alpha2(), c.Alpha3()} {
		if value == "" || value == "0" {
			return ErrMissingAttributes
		}
	}
	return nil
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func invalidValue(err error) error {
	return fmt.Errorf("%w: %w", ErrInvalidValue, err)
}
