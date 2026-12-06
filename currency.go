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
type Currency struct {
	code     string
	name     string
	numeric  int
	minor    int
	detailed bool
}

// Code returns the three-letter ISO 4217 code, such as "EUR".
func (c Currency) Code() string { return c.code }

// String returns the code, or "" for the zero value.
func (c Currency) String() string { return c.code }

// IsZero reports whether c is the zero value, which is no currency.
func (c Currency) IsZero() bool { return c == Currency{} }

// Name returns the currency's name, such as "Euro".
func (c Currency) Name() string { return c.name }

// Numeric returns the ISO 4217 numeric code as an integer, such as 978; write it as %03d for the
// three digits of the standard. PHP returns the data's value as it finds it: an integer for most
// currencies, and a zero-padded string such as "036" for BOB, BTN and AUD.
func (c Currency) Numeric() int { return c.numeric }

// MinorUnit returns the number of decimal digits of the minor unit, such as 2 for cents.
func (c Currency) MinorUnit() int { return c.minor }

// MarshalJSON writes the fields the currency has, under the upstream's names, and null for the zero
// value.
func (c Currency) MarshalJSON() ([]byte, error) {
	if c.code == "" {
		return []byte("null"), nil
	}
	obj := attr.New()
	obj.Set("iso_4217_code", c.code)
	if c.detailed {
		obj.Set("iso_4217_name", c.name)
		obj.Set("iso_4217_numeric", int64(c.numeric))
		obj.Set("iso_4217_minor_unit", int64(c.minor))
	}
	return attr.Marshal(obj)
}

// currencyFrom builds the currency named code from its upstream record. Without a record the
// currency has the code alone.
func currencyFrom(code string, details any) Currency {
	c := Currency{code: code}
	if _, ok := details.(*attr.Object); !ok {
		return c
	}
	c.detailed = true
	c.name = asString(entryValue(details, "iso_4217_name"))
	switch n := entryValue(details, "iso_4217_numeric").(type) {
	case int64:
		c.numeric = int(n)
	case string:
		c.numeric, _ = strconv.Atoi(n)
	}
	if n, ok := entryValue(details, "iso_4217_minor_unit").(int64); ok {
		c.minor = int(n)
	}
	return c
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
// "Eur". An unknown code gives an error that errors.Is reports as ErrInvalidCurrency.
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
