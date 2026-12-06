// Package countrycode resolves an ISO 3166-1 alpha-2 code the way PHP's country() does: compared
// without regard to case, against the countries in the data.
package countrycode

import (
	"errors"
	"fmt"

	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
)

// ErrInvalidCountry: no country has the code. PHP throws CountryLoaderException.
var ErrInvalidCountry = errors.New("countries: unknown country code")

// Index returns the position of code in codetable.Countries, or an error that errors.Is reports
// as ErrInvalidCountry.
func Index(code string) (int, error) {
	i, ok := codetable.CountryIndex(code)
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrInvalidCountry, Clip(code))
	}
	return i, nil
}

// Clip shortens a code for an error message.
func Clip(code string) string {
	const max = 32
	if len(code) <= max {
		return code
	}
	return code[:max] + "…"
}
