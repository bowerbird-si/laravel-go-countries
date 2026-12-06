package countryrule_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/countryrule"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// order is a form that ships to a country and is paid in a currency.
type order struct {
	Country  string `json:"country"`
	Currency string `json:"currency"`
}

func (f *order) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Country, rule.Required, countryrule.Country()),
		rule.Field(&f.Currency, rule.Required, countryrule.Currency()),
	)
}

// A request goes through the rules in a Laravel for Go route (a bare one here, so the test needs
// no CSRF token): a valid form passes, and an invalid one answers 422 with the rules' messages.
func TestRoute(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Routes: laravel.Routes{Bare: func(router *routing.Router, _ *config.Config) {
			router.Post("/checkout", func(r *web.Request) *web.Response {
				form, err := r.Validate[order]()
				if err != nil {
					return web.Fail(err)
				}
				country, _ := countries.Lookup(form.Country)
				return web.JSON(map[string]string{"country": country.Name(), "currency": form.Currency})
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})

	response := post(t, app, `/checkout`, `{"country":"eg","currency":"EGP"}`)
	var answered map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &answered); err != nil {
		t.Fatalf("a valid form: status %d, body %s: %v", response.Code, response.Body, err)
	}
	// The framework writes a map's keys in no fixed order, so the test compares the fields.
	if response.Code != http.StatusOK || len(answered) != 2 || answered["country"] != "Egypt" || answered["currency"] != "EGP" {
		t.Errorf("a valid form: status %d, body %s", response.Code, response.Body)
	}

	response = post(t, app, `/checkout`, `{"country":"belgium","currency":"x"}`)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("an invalid form: status %d, body %s", response.Code, response.Body)
	}
	var got struct {
		Message string              `json:"message"`
		Errors  map[string][]string `json:"errors"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for field, want := range map[string][]string{
		"country":  {"The country field must be a valid country code."},
		"currency": {"The currency field must be a valid currency code."},
	} {
		if message := got.Errors[field]; len(message) != 1 || message[0] != want[0] {
			t.Errorf("%s: got %v, want %v", field, got.Errors[field], want)
		}
	}
	if got.Message == "" || len(got.Errors) != 2 {
		t.Errorf("message %q, errors %v", got.Message, got.Errors)
	}

	response = post(t, app, `/checkout`, `{"currency":"EUR"}`)
	if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "The country field is required.") {
		t.Errorf("a missing country: status %d, body %s", response.Code, response.Body)
	}
}

func post(t *testing.T, app *laravel.App, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response := httptest.NewRecorder()
	app.ServeHTTP(response, request)
	return response
}
