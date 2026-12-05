package countryrule_test

import (
	"context"
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-countries/countryrule"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type address struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

func (f *address) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, countryrule.Country()),
		rule.Field(&f.Currency, countryrule.Currency()),
	)
}

// The quick start of the countryrule package: the README and the guide show it, and CI runs it.
func Example() {
	errs, err := validation.Validate(context.Background(), &address{Country: "nl", Currency: "euro"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(errs.Messages("country"), errs.Messages("currency"))
	// Output:
	// [] [The currency field must be a valid currency code.]
}

// The rules take the code in any case, and a defined string type.
func ExampleCountry() {
	type code string
	form := struct {
		Country code `json:"country"`
	}{"Nl"}
	errs, _ := validation.Validate(context.Background(), &form, rule.Field(&form.Country, countryrule.Country()))
	fmt.Println(len(errs))
	// Output:
	// 0
}

// Message replaces the default message. It may hold the framework's placeholders.
func ExampleCountryRule_Message() {
	form := struct {
		Country string `json:"country"`
	}{"Belgium"}
	errs, _ := validation.Validate(context.Background(), &form,
		rule.Field(&form.Country, rule.Required, countryrule.Country().Message("Pick a country for :attribute.")))
	fmt.Println(errs.Messages("country"))
	// Output:
	// [Pick a country for country.]
}
