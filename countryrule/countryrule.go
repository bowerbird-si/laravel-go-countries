// Package countryrule adds the country and currency validation rules of rinvex/countries to
// Laravel for Go.
//
// Both rules are what PHP's CountryServiceProvider registers. They take a string of two or three
// characters that is the code of a country or a currency, compared without regard to case. Like
// every rule that is not a presence rule, Laravel for Go skips them for a value that is missing,
// null or blank; add rule.Required when the field must be filled.
//
// A rule is a value placed on a field, so there is no service provider to register:
//
//	rule.Field(&f.Country, rule.Required, countryrule.Country()),
//	rule.Field(&f.Currency, countryrule.Currency()),
//
// The failure messages are in English (CountryMessage, CurrencyMessage), and Message replaces them.
// The guide's page "Validation" (docs/validation.md) shows the rules in a form and a route.
package countryrule

import (
	"context"
	"reflect"
	"unicode/utf8"

	"github.com/bowerbird-si/laravel-go-countries"
	"go.laravel.com/validation"
)

// Default messages, for an application that supplies none. PHP fails with the translation keys
// validation.invalid_country and validation.invalid_currency, which the upstream package ships no
// translation for; these say the same in English, with Laravel's placeholders.
const (
	CountryMessage  = "The :attribute field must be a valid country code."
	CurrencyMessage = "The :attribute field must be a valid currency code."
)

// CountryRule is PHP's `country` rule: the value must be the two-letter ISO 3166-1 alpha-2 code
// of a country, such as "NL", "nl" or "Nl". The zero value is ready to use; Country returns it.
type CountryRule struct{ message string }

// Country returns the `country` rule, the one PHP's provider registers by that name.
func Country() CountryRule { return CountryRule{} }

// Message returns a rule that fails with text instead of CountryMessage. The text may hold the
// framework's placeholders, such as :attribute. Go-only: PHP's rule carries no message; the
// validator's translation does.
func (r CountryRule) Message(text string) CountryRule {
	r.message = text
	return r
}

// Validate implements validation.Rule. Any value but a string fails, as PHP's is_string does.
func (r CountryRule) Validate(_ context.Context, field validation.Field) error {
	return check(field, 2, countries.Valid, r.message, CountryMessage, "country")
}

// CurrencyRule is PHP's `currency` rule: the value must be the three-letter ISO 4217 code of a
// currency, such as "EUR", "eur" or "Eur". The zero value is ready to use.
type CurrencyRule struct{ message string }

// Currency returns the `currency` rule, the one PHP's provider registers by that name.
func Currency() CurrencyRule { return CurrencyRule{} }

// Message returns a rule that fails with text instead of CurrencyMessage. Go-only: PHP's rule
// carries no message; the validator's translation does.
func (r CurrencyRule) Message(text string) CurrencyRule {
	r.message = text
	return r
}

// Validate implements validation.Rule. Any value but a string fails, as PHP's is_string does.
func (r CurrencyRule) Validate(_ context.Context, field validation.Field) error {
	return check(field, 3, validCurrency, r.message, CurrencyMessage, "currency")
}

func validCurrency(code string) bool {
	_, err := countries.LookupCurrency(code)
	return err == nil
}

// check is PHP's rule: a string of exactly length characters whose code, case-folded, is known. A
// code of that many letters is at most three bytes a letter, so a longer text is refused before
// its characters are counted.
func check(field validation.Field, length int, known func(string) bool, message, defaultMessage, name string) error {
	if value := reflect.ValueOf(field.Value); value.IsValid() && value.Kind() == reflect.String {
		if text := value.String(); len(text) <= 3*length && utf8.RuneCountInString(text) == length && known(text) {
			return nil
		}
	}
	if message == "" {
		message = defaultMessage
	}
	return &validation.Failure{Rule: name, Message: message}
}
