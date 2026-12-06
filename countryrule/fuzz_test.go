package countryrule_test

import (
	"errors"
	"testing"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/countryrule"
	"go.laravel.com/validation"
)

// FuzzRule feeds arbitrary strings to the two rules. Each answers as its own definition says: a
// string of exactly two or three characters whose code the data knows. The seed corpus is in
// countryrule/testdata/fuzz/FuzzRule.
func FuzzRule(f *testing.F) {
	for _, seed := range []string{"nl", "NL", "nld", "", " ", "\x00", "\u00A0", "İT", "ßp", "euro", "🇺🇸", "US ", "\u0130T"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		for name, validated := range map[string]validation.Rule{"country": countryrule.Country(), "currency": countryrule.Currency()} {
			err := validated.Validate(t.Context(), validation.Field{Path: name, Value: value, Present: true})
			var failure *validation.Failure
			failed := errors.As(err, &failure)
			if err != nil && !failed {
				t.Fatalf("%s = %q: %v", name, value, err)
			}
			length, known := 2, countries.Valid(value)
			if name == "currency" {
				_, err := countries.LookupCurrency(value)
				length, known = 3, err == nil
			}
			if passes := utf8.RuneCountInString(value) == length && known; failed == passes {
				t.Fatalf("%s = %q: the rule fails = %v, and passes by its definition = %v", name, value, failed, passes)
			}
		}
	})
}
