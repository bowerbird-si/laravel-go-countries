package countries

import (
	"fmt"
	"slices"
	"strconv"
	"sync"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/countrycode"
)

// Currency is an ISO 4217 currency. Values are comparable.
//
// A currency from a full record has every field. One from the short list, where the upstream keeps
// only the code, has the code alone, and the other getters return zero values.
//
// A currency marshals to the record the data holds, as PHP's getCurrency() returns it. A record of
// the four ISO 4217 fields with their usual types is written from the fields; any other record the
// application set, a list or a scalar included, is written as it is, and then holds a pointer, so
// compare currencies by Code.
type Currency struct {
	code        string
	name        string
	numeric     int
	minor       int
	detailed    bool
	numericText string     // the numeric code as the data spells it, when that is a zero-padded string
	record      *rawRecord // a record that is not the four ISO 4217 fields with their usual types
}

// Code returns the three-letter ISO 4217 code, such as "EUR": the array key of PHP's currency
// record, or its iso_4217_code field.
func (c Currency) Code() string { return c.code }

// String returns the code, or "" for the zero value. Go-only: PHP has no such method.
func (c Currency) String() string { return c.code }

// IsZero reports whether c is the zero value, which is no currency. Go-only: PHP has no such
// method.
func (c Currency) IsZero() bool { return c == Currency{} }

// Name returns the currency's name, such as "Euro": PHP's iso_4217_name.
func (c Currency) Name() string { return c.name }

// Numeric returns the ISO 4217 numeric code as an integer, such as 978; write it as %03d for the
// three digits of the standard. PHP returns the data's value as it finds it: an integer for most
// currencies, and a zero-padded string such as "036" for BOB, BTN and AUD. The JSON keeps that
// spelling.
func (c Currency) Numeric() int { return c.numeric }

// MinorUnit returns the number of decimal digits of the minor unit, such as 2 for cents: PHP's
// iso_4217_minor_unit.
func (c Currency) MinorUnit() int { return c.minor }

// MarshalJSON writes the record the data holds, under the upstream's names: null for the zero value,
// the code alone for a currency of the short list, and the four fields in their usual types.
func (c Currency) MarshalJSON() ([]byte, error) {
	switch {
	case c.record != nil:
		return attr.Marshal(c.record.value)
	case c.code == "":
		return []byte("null"), nil
	}
	obj := attr.New()
	obj.Set("iso_4217_code", c.code)
	if c.detailed {
		obj.Set("iso_4217_name", c.name)
		if c.numericText != "" {
			obj.Set("iso_4217_numeric", c.numericText)
		} else {
			obj.Set("iso_4217_numeric", int64(c.numeric))
		}
		obj.Set("iso_4217_minor_unit", int64(c.minor))
	}
	return attr.Marshal(obj)
}

// currencyFrom builds the currency named code from the record the data holds under it. PHP's
// getCurrency() returns that record: an associative array with the ISO 4217 fields, which the
// getters read; a list, whose first element names the code; or a scalar, which leaves the code alone.
// A record of another shape is kept as it is, for the JSON.
func currencyFrom(code string, details any) Currency {
	c := Currency{code: code}
	read := details
	if list, ok := details.([]any); ok {
		c.record = &rawRecord{value: list}
		if len(list) == 0 {
			return c
		}
		read = list[0]
	}
	obj, ok := read.(*attr.Object)
	if !ok {
		return c
	}
	// PHP returns the record, whose own code is the one inside it.
	if s, ok := entryValue(obj, "iso_4217_code").(string); ok && s != "" {
		c.code = s
	}
	if _, ok := details.(*attr.Object); !ok {
		return c
	}
	c.detailed = true
	c.name = asString(entryValue(obj, "iso_4217_name"))
	switch n := entryValue(obj, "iso_4217_numeric").(type) {
	case int64:
		c.numeric = int(n)
	case string:
		c.numeric, _ = strconv.Atoi(n)
		c.numericText = n
	}
	if n, ok := entryValue(obj, "iso_4217_minor_unit").(int64); ok {
		c.minor = int(n)
	}
	if !usualRecord(obj) {
		c.record = &rawRecord{value: obj}
	}
	return c
}

// usualRecord reports whether a currency record holds exactly the four ISO 4217 fields with their
// usual types: a string code, a string name, an integer minor unit and an integer numeric code, or
// a zero-padded three-digit string for the three currencies the upstream writes that way.
func usualRecord(obj *attr.Object) bool {
	if obj.Len() != 4 {
		return false
	}
	_, codeIsString := entryValue(obj, "iso_4217_code").(string)
	_, nameIsString := entryValue(obj, "iso_4217_name").(string)
	_, minorIsInt := entryValue(obj, "iso_4217_minor_unit").(int64)
	_, numericIsInt := entryValue(obj, "iso_4217_numeric").(int64)
	padded := false
	if text, ok := entryValue(obj, "iso_4217_numeric").(string); ok {
		padded = len(text) == 3 && text[0] == '0' && text[1] >= '0' && text[1] <= '9' && text[2] >= '0' && text[2] <= '9'
	}
	return codeIsString && nameIsString && minorIsInt && (numericIsInt || padded)
}

var (
	currencyOnce sync.Once
	currencyList []Currency
)

// Currencies returns every currency of every country, sorted by code: PHP's currencies(true). When
// countries describe a currency differently, the last country in All's order decides, as in PHP.
func Currencies() []Currency {
	loadCurrencies()
	return slices.Clone(currencyList)
}

// CurrencyCodes returns the code of every currency, sorted: PHP's currencies().
func CurrencyCodes() []string {
	loadCurrencies()
	codes := make([]string, len(currencyList))
	for i, c := range currencyList {
		codes[i] = c.code
	}
	return codes
}

// LookupCurrency returns the currency with the given ISO 4217 code, such as "EUR", "eur" or
// "Eur". An unknown code gives an error that errors.Is reports as ErrInvalidCurrency. Go-only: PHP
// has currencies(), the list, and no lookup by code.
func LookupCurrency(code string) (Currency, error) {
	loadCurrencies()
	i, ok := codetable.CurrencyIndex(code)
	if !ok {
		return Currency{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, countrycode.Clip(code))
	}
	return currencyList[i], nil
}

// loadCurrencies runs CurrencyLoader::currencies(true) once over the long list: every currency of
// every country, the last country's description winning, sorted by code.
func loadCurrencies() {
	currencyOnce.Do(func() {
		last := map[string]Currency{}
		for _, r := range all() {
			if entry, ok := r.attrs.Get("currency"); ok {
				if currencies, ok := entry.(*attr.Object); ok {
					attr.Each(currencies, func(key string, value any) bool {
						last[key] = currencyFrom(key, value)
						return true
					})
				}
			}
		}
		codes := make([]string, 0, len(last))
		for code := range last {
			codes = append(codes, code)
		}
		slices.Sort(codes)
		currencyList = make([]Currency, len(codes))
		for i, code := range codes {
			currencyList[i] = last[code]
		}
	})
}
