package countries

import "github.com/bowerbird-si/laravel-go-countries/internal/attr"

// SetUnchecked is With without the check New makes. It is for the conformance tests: PHP's set()
// changes a record in place whatever it does to the mandatory attributes, and the fixtures hold
// what PHP's getters then answer. Go programs use With.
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
