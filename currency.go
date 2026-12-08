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
// A currency marshals to the record the data holds, as PHP's getCurrency() returns it: the four ISO
// 4217 fields in their order, with their numbers as they are spelled. A record of another shape that
// the application set is written as it is, and then holds a pointer, so compare such currencies by
// Code.
type Currency struct {
	present      bool // a record or a code was read; the zero value has none
	code         string
	name         string
	numericValue int64      // the numeric code as the data holds it, for Numeric() and the JSON
	minorValue   int64      // the minor unit as the data holds it, for MinorUnit() and the JSON
	detailed     bool       // the four ISO 4217 fields were read
	order        [4]uint8   // where each of them stands in the record: code, numeric, name, minor unit
	numericText  string     // the numeric code as the data spells it, when that is a zero-padded string
	record       *rawRecord // an array that is not the four ISO 4217 fields with their usual types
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

// Numeric returns the ISO 4217 numeric code as an int64, such as 978; write it as %03d for the
// three digits of the standard. It is the data's integer, the same on every architecture. PHP
// returns the data's value as it finds it: an integer for most currencies, and a zero-padded
// string such as "036" for BOB, BTN and AUD. The JSON keeps that spelling. An invalid or out-of-range numeric string
// gives zero.
func (c Currency) Numeric() int64 { return c.numericValue }

// MinorUnit returns the number of decimal digits of the minor unit, such as 2 for cents, as an
// int64: PHP's iso_4217_minor_unit.
func (c Currency) MinorUnit() int64 { return c.minorValue }

// The four ISO 4217 fields, in the order the struct keeps them.
var currencyFields = [4]string{"iso_4217_code", "iso_4217_numeric", "iso_4217_name", "iso_4217_minor_unit"}

// MarshalJSON writes the record the data holds, under the upstream's names: null for the zero value,
// an object of the code alone for a currency of the short list, and the four fields where the record
// has them, an empty code included. Go-only: encoding/json calls it.
func (c Currency) MarshalJSON() ([]byte, error) {
	switch {
	case !c.present:
		return []byte("null"), nil
	case c.record != nil:
		return attr.Marshal(c.record.value)
	}
	values := [4]any{c.code, c.numericValue, c.name, c.minorValue}
	if c.numericText != "" {
		values[1] = c.numericText
	}
	obj := attr.New()
	if !c.detailed {
		obj.Set(currencyFields[0], values[0])
		return attr.Marshal(obj)
	}
	for position := range uint8(4) {
		for field, value := range values {
			if c.order[field] == position {
				obj.Set(currencyFields[field], value)
			}
		}
	}
	return attr.Marshal(obj)
}

// currencyFrom builds the currency named code from the record the data holds under it. PHP's
// getCurrency() returns that record: an associative array with the ISO 4217 fields, which the
// getters read; a list, whose first element is read for them; or a scalar, which is the code alone.
// A record of another shape is kept as it is, for the JSON.
func currencyFrom(code string, details any) Currency {
	c := Currency{present: true, code: code}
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
	// The record's own code is the code, an empty one included.
	if s, ok := entryValue(obj, "iso_4217_code").(string); ok {
		c.code = s
	}
	if _, ok := details.(*attr.Object); !ok {
		return c
	}
	c.name = asString(entryValue(obj, "iso_4217_name"))
	switch n := entryValue(obj, "iso_4217_numeric").(type) {
	case int64:
		c.numericValue = n
	case string:
		if parsed, err := strconv.ParseInt(n, 10, 64); err == nil {
			c.numericValue = parsed
		}
		c.numericText = n
	}
	c.minorValue, _ = entryValue(obj, "iso_4217_minor_unit").(int64)
	if order, usual := usualRecord(obj); usual {
		c.detailed, c.order = true, order
	} else {
		c.record = &rawRecord{value: obj}
	}
	return c
}

// usualRecord reports whether a currency record holds exactly the four ISO 4217 fields with their
// usual types, and where each of them stands.
func usualRecord(obj *attr.Object) ([4]uint8, bool) {
	var order [4]uint8
	if obj.Len() != len(order) {
		return order, false
	}
	var seen uint8
	for i := range uint8(len(order)) {
		key, value := obj.At(int(i))
		field := slices.Index(currencyFields[:], key)
		if field < 0 || !usualValue(field, value) {
			return order, false
		}
		order[field] = i
		seen |= 1 << field
	}
	return order, seen == 1<<len(order)-1
}

// usualValue reports whether value has the type the upstream writes for an ISO 4217 field: a text
// for the code and the name, an integer for the minor unit, and an integer or a zero-padded
// three-digit text for the numeric code.
func usualValue(field int, value any) bool {
	switch field {
	case 0, 2:
		_, ok := value.(string)
		return ok
	case 3:
		_, ok := value.(int64)
		return ok
	}
	if _, ok := value.(int64); ok {
		return true
	}
	text, ok := value.(string)
	return ok && len(text) == 3 && text[0] == '0' && text[1] >= '0' && text[1] <= '9' && text[2] >= '0' && text[2] <= '9'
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
	// Resolve the code (including PHP-style case expansions) before loading the records.
	i, ok := codetable.CurrencyIndex(code)
	if !ok {
		return Currency{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, countrycode.Clip(code))
	}
	loadCurrencies()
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
