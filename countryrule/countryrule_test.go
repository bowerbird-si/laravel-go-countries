package countryrule_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/countryrule"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const fixturesDir = "../testdata/conformance"

func text(v any) string {
	s, _ := v.(string)
	return s
}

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

// checkout is a form with the two rules, as an application writes them.
type checkout struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

func (f *checkout) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, countryrule.Country()),
		rule.Field(&f.Currency, countryrule.Currency()),
	)
}

func TestRulesInAForm(t *testing.T) {
	for _, c := range []struct {
		form     checkout
		country  []string
		currency []string
	}{
		{checkout{"be", "EUR"}, nil, nil},
		{checkout{"bel", "e"},
			[]string{"The country field must be a valid country code."},
			[]string{"The currency field must be a valid currency code."}},
	} {
		form := c.form
		errs, err := (validation.Validator{}).Validate(t.Context(), validation.Input{Target: &form})
		if err != nil {
			t.Fatal(err)
		}
		if got := errs.Messages("country"); !reflect.DeepEqual(got, c.country) {
			t.Errorf("form %v: country messages = %v, want %v", c.form, got, c.country)
		}
		if got := errs.Messages("currency"); !reflect.DeepEqual(got, c.currency) {
			t.Errorf("form %v: currency messages = %v, want %v", c.form, got, c.currency)
		}
	}
}

// submitted is a form whose two fields take any value, as PHP's validator received them.
type submitted struct {
	Country  any `json:"country"`
	Currency any `json:"currency"`
}

// runRules validates one field of a form that holds value under the given rules. With no value the
// field is missing from the submitted data.
func runRules(t *testing.T, name string, value any, given bool, rules ...validation.Rule) validation.Errors {
	t.Helper()
	var form submitted
	field := &form.Country
	if name == "currency" {
		field = &form.Currency
	}
	input := validation.Input{Target: &form, Fields: []validation.FieldRules{rule.Field(field, rules...)}}
	if given {
		*field = value
	} else {
		input.Data = map[string]any{} // the request does not carry the field
	}
	errs, err := (validation.Validator{}).Validate(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	return errs
}

// The shared fixtures hold what PHP's validator answered for the two rules through Laravel's
// validator with the package provider booted. Laravel calls a rule for every submitted value but a
// blank one, and blank is what trim() empties: a space, a tab, a newline, a carriage return, a NUL
// and a vertical tab.
//
// Laravel for Go decides blank its own way: it skips the rule for a null and for every Unicode
// white space, and runs it for a NUL. The form therefore answers differently from PHP's for the
// inputs in portPasses, which the diverged rows countries.laravel.validation_country and
// validation_currency record.
var (
	// skippedByPHP: Laravel never called its rule for the value.
	skippedByPHP = map[string]bool{"empty": true, "blank": true, "nul": true, "tab": true, "vertical-tab": true, "carriage-return": true}
	// portPasses: whether the port's form passes the value, where PHP's validator decides by trim().
	portPasses = map[string]bool{
		"missing": true, "empty": true, "blank": true, "null": true,
		"nul": false, "tab": true, "vertical-tab": true, "form-feed": true, "carriage-return": true,
		"nbsp": true, "em-space": true, "ideographic-space": true, "zero-width-space": false,
	}
)

func TestConformanceValidation(t *testing.T) {
	doc := fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, fixturesDir, "validation.json")))
	defaultMessage := map[string]string{"country": countryrule.CountryMessage, "currency": countryrule.CurrencyMessage}
	for _, name := range []string{"country", "currency"} {
		var validated validation.Rule
		if name == "country" {
			validated = countryrule.Country()
		} else {
			validated = countryrule.Currency()
		}
		cases := section(t, fixtures.Object(t, fixtures.Get(doc, "rules")), name)
		if len(cases) != 37 {
			t.Fatalf("%s has %d cases; this runner expects 37", name, len(cases))
		}
		for _, c := range cases {
			id := text(fixtures.Get(c, "id"))
			value := fixtures.Get(c, "value")
			passes := fixtures.Get(c, "passes") == true
			t.Run(id, func(t *testing.T) {
				suffix := strings.TrimPrefix(id, "validation-"+name+"-")
				var errs validation.Errors
				if suffix == "missing" {
					errs = runRules(t, name, nil, false, validated)
				} else {
					errs = runRules(t, name, fixtures.Go(value), true, validated)
				}
				fails := len(errs.Messages(name)) != 0
				if want, lifecycle := portPasses[suffix]; lifecycle {
					// A value the validator decides about before the rule runs.
					if fails == want {
						t.Errorf("%s = %s: the form fails = %v; the port is documented to pass = %v (PHP passes = %v)", name, fixtures.Show(value), fails, want, passes)
					}
				} else if fails == passes {
					t.Errorf("%s %s: the form fails = %v; PHP %s", name, fixtures.Show(value), fails, map[bool]string{true: "passes", false: "fails"}[passes])
				}
				if suffix == "missing" {
					return
				}
				// Called with PHP's value, the rule itself fails every value but a code, as PHP's
				// rule does where Laravel called it.
				err := validated.Validate(t.Context(), validation.Field{Path: name, Value: fixtures.Go(value), Present: true})
				var failure *validation.Failure
				failed := errors.As(err, &failure)
				if err != nil && !failed {
					t.Fatalf("%s %s: the rule gives %v", name, fixtures.Show(value), err)
				}
				if failed == passes && !skippedByPHP[suffix] {
					t.Fatalf("%s %s: the rule fails = %v; PHP %s", name, fixtures.Show(value), failed, map[bool]string{true: "passes", false: "fails"}[passes])
				}
				if !passes && (failure.Rule != name || failure.Message != defaultMessage[name]) {
					t.Errorf("the failure is %q with %q; want rule %q and the default message", failure.Rule, failure.Message, name)
				}
			})
		}
	}

	// validation-registered-by-the-provider: PHP's provider registers both rules.
	for _, c := range section(t, doc, "provider") {
		if value := fixtures.Object(t, fixtures.Get(c, "value")); fixtures.Get(value, "country") != true || fixtures.Get(value, "currency") != true {
			t.Fatalf("%s: PHP's validator does not accept both rules", text(fixtures.Get(c, "id")))
		}
		if err := countryrule.Country().Validate(t.Context(), validation.Field{Path: "x", Value: "be", Present: true}); err != nil {
			t.Errorf("the country rule rejects be: %v", err)
		}
		if err := countryrule.Currency().Validate(t.Context(), validation.Field{Path: "x", Value: "eur", Present: true}); err != nil {
			t.Errorf("the currency rule rejects eur: %v", err)
		}
	}

	// validation-rules-are-not-implicit: blank passes without Required and fails with it, and so
	// does a missing field.
	for _, c := range section(t, doc, "implicit") {
		if value := fixtures.Object(t, fixtures.Get(c, "value")); fixtures.Get(value, "blank-passes-without-required") != true ||
			fixtures.Get(value, "blank-fails-with-required") != true || fixtures.Get(value, "missing-fails-with-required") != true {
			t.Fatalf("%s: PHP's rules are implicit; the fixture changed", text(fixtures.Get(c, "id")))
		}
		if errs := runRules(t, "country", " ", true, countryrule.Country()); len(errs.Messages("country")) != 0 {
			t.Errorf("a blank country fails without Required: %v", errs)
		}
		if errs := runRules(t, "country", " ", true, rule.Required, countryrule.Country()); len(errs.Messages("country")) != 1 {
			t.Errorf("a blank country with Required gives %v", errs)
		}
		if errs := runRules(t, "currency", nil, false, rule.Required, countryrule.Currency()); len(errs.Messages("currency")) != 1 {
			t.Errorf("a missing currency with Required gives %v", errs)
		}
	}
}

// Through the framework's validator the rules do not run for a null or a blank value. Laravel for
// Go's blank set is wider than PHP Laravel's, which is trim's set: space, tab, newline, carriage
// return, NUL and vertical tab. PHP also runs its rules for a null. So the form passes where PHP
// fails for a null, a form feed and the Unicode spaces, and fails where PHP passes for a NUL. The
// rule itself answers as PHP's rule does for every one of these values (TestConformanceValidation).
func TestLifecycleThroughTheFramework(t *testing.T) {
	for name, validated := range map[string]validation.Rule{"country": countryrule.Country(), "currency": countryrule.Currency()} {
		for _, c := range []struct {
			value      any
			phpPasses  bool
			portPasses bool
		}{
			{nil, false, true},
			{"\x00", true, false},
			{"\t", true, true},
			{"\v", true, true},
			{"\f", false, true},
			{"\r", true, true},
			{"\u00A0", false, true},
			{"\u2003", false, true},
			{"\u3000", false, true},
			{"\u200B", false, false},
		} {
			errs := runRules(t, name, c.value, true, validated)
			if passes := len(errs.Messages(name)) == 0; passes != c.portPasses {
				t.Errorf("%s = %q: the form passes = %v, want %v (PHP Laravel passes = %v)", name, c.value, passes, c.portPasses, c.phpPasses)
			}
		}
	}
}

type code string

// Laravel's own text rules take a defined string type; so do these.
func TestRuleTakesADefinedStringType(t *testing.T) {
	var form struct {
		Country code `json:"country"`
	}
	for _, c := range []struct {
		value code
		fails bool
	}{
		{"NL", false}, {"nl", false}, {"nld", true}, {"NL ", true}, {"İT", true}, {"🇺🇸", true}, {"U1", true},
	} {
		form.Country = c.value
		errs, err := validation.Validate(t.Context(), &form, rule.Field(&form.Country, countryrule.Country()))
		if err != nil || (len(errs.Messages("country")) != 0) != c.fails {
			t.Errorf("country = %q: messages %v, error %v; fails = %v", c.value, errs, err, c.fails)
		}
	}
}

// PHP's is_string rejects everything but a string, and so does the rule.
func TestValuesThatAreNotStringsFail(t *testing.T) {
	var nilPointer *string
	for name, validated := range map[string]validation.Rule{"country": countryrule.Country(), "currency": countryrule.Currency()} {
		for _, value := range []any{
			nil, 12, int64(840), 1.5, true, false, []any{}, []any{"us"}, []string{"u", "s"}, [2]string{"u", "s"},
			map[string]any{"code": "us"}, struct{ Code string }{"us"}, nilPointer,
		} {
			if err := validated.Validate(t.Context(), validation.Field{Path: "x", Value: value, Present: true}); err == nil {
				t.Errorf("%s: %v passes", name, value)
			}
		}
	}
}

func TestMessageOverride(t *testing.T) {
	form := struct {
		Country  code `json:"country"`
		Currency code `json:"currency"`
	}{"xx", "x"}
	errs, err := validation.Validate(t.Context(), &form,
		rule.Field(&form.Country, countryrule.Country().Message("Pick a country, :attribute.")),
		rule.Field(&form.Currency, countryrule.Currency().Message("Pick a currency.")))
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("country"); !reflect.DeepEqual(got, []string{"Pick a country, country."}) {
		t.Errorf("country messages = %v", got)
	}
	if got := errs.Messages("currency"); !reflect.DeepEqual(got, []string{"Pick a currency."}) {
		t.Errorf("currency messages = %v", got)
	}
}

// Composed with rule.Required, a blank, a missing and a null field fail, as PHP's
// "required|country" does.
func TestRequiredComposition(t *testing.T) {
	for _, c := range []struct {
		name  string
		value any
		given bool
	}{
		{"country", " ", true}, {"country", "", true}, {"country", nil, false}, {"country", nil, true},
		{"currency", nil, false},
	} {
		var validated validation.Rule = countryrule.Country()
		if c.name == "currency" {
			validated = countryrule.Currency()
		}
		if errs := runRules(t, c.name, c.value, c.given, rule.Required, validated); len(errs.Messages(c.name)) != 1 {
			t.Errorf("%s = %v (submitted %v) with Required gives %v", c.name, c.value, c.given, errs)
		}
	}
	var form struct {
		Country code `json:"country"`
	}
	for _, c := range []struct {
		value    code
		messages []string
	}{
		{"xx", []string{"The country field must be a valid country code."}},
		{"nl", nil},
	} {
		form.Country = c.value
		errs, err := validation.Validate(t.Context(), &form, rule.Field(&form.Country, rule.Required, countryrule.Country()))
		if err != nil || !reflect.DeepEqual(errs.Messages("country"), c.messages) {
			t.Errorf("country %q under Required gives %v, %v; want %v", c.value, errs, err, c.messages)
		}
	}
}
