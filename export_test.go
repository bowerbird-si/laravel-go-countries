package countries

import (
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// SetUnchecked is With without the check New makes. It is for the tests: PHP's set() changes a
// record in place whatever it does to the mandatory attributes, and the fixtures hold what PHP's
// getters then answer. Go programs use With.
func SetUnchecked(c Country, key string, value any) (Country, error) {
	v, err := attr.FromGo(value)
	if err != nil {
		return Country{}, invalidValue(err)
	}
	attrs := attr.New()
	if c.rec != nil {
		attrs = c.rec.attrs.Clone()
	}
	attrs.Set(key, v)
	return Country{rec: &record{attrs: attrs}}, nil
}

// WhereGet is what WherePath compares for a country: the value the segments read from its record,
// wildcards included.
func WhereGet(c Country, segments []string) any {
	if c.rec == nil {
		return nil
	}
	return loaderGet(c.rec.attrs, segments)
}

// WhereMatch is the comparison WherePath makes: PHP's `retrieved operator value` for a value the
// application passes as JSON.
func WhereMatch(retrieved, value any, operator string) (bool, error) {
	compare, err := attr.FromGo(value)
	if err != nil {
		return false, invalidValue(err)
	}
	return phpcmp.Match(retrieved, compare, operator)
}
