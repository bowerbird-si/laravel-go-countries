package countries

import (
	"embed"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/bundle"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/countrycode"
)

// Errors, matched with errors.Is.
var (
	// ErrInvalidCountry: no country has the code. PHP throws CountryLoaderException.
	ErrInvalidCountry = countrycode.ErrInvalidCountry
	// ErrInvalidCurrency: no currency has the code.
	ErrInvalidCurrency = errors.New("countries: unknown currency code")
	// ErrMissingAttributes: a record lacks one of the six attributes every country needs, the check
	// PHP's Country constructor makes.
	ErrMissingAttributes = errors.New("countries: missing mandatory country attributes")
	// ErrInvalidOperator: Where got an operator it does not know. PHP uses = for one.
	ErrInvalidOperator = errors.New("countries: unknown where operator")
	// ErrInvalidPath: a Where path is too long.
	ErrInvalidPath = errors.New("countries: invalid where path")
	// ErrInvalidValue: a value passed to New or With is not JSON data.
	ErrInvalidValue = errors.New("countries: invalid attribute value")
)

//go:embed data
var embedded embed.FS

var (
	countryFiles     = bundle.New(embedded, "data/countries")
	translationFiles = bundle.New(embedded, "data/translations")
	listFiles        = bundle.New(embedded, "data/lists")

	// countryRecords caches each country's record by its position in codetable.Countries.
	countryRecords [len(codetable.Countries)]atomic.Pointer[record]

	longlist  list
	shortlist list
)

// list is one of the two upstream lists, read on first use. A failure is kept, so every caller
// reports the same one.
type list struct {
	once    sync.Once
	records []*record
	err     error
}

func (l *list) load(name string) ([]*record, error) {
	l.once.Do(func() {
		data, err := listFiles.Open(name + ".json")
		if err == nil {
			var attrs *attr.Object
			if attrs, err = attr.Parse(data); err == nil {
				l.records = make([]*record, attrs.Len())
				for i := range l.records {
					key, value := attrs.At(i)
					if l.records[i], err = newRecord(value); err != nil {
						err = fmt.Errorf("%s: %w", key, err)
						break
					}
				}
			}
		}
		l.err = err
	})
	return l.records, l.err
}

// all returns the records of the long list, which Where and the currency loader read.
func all() []*record {
	records, err := longlist.load("longlist")
	if err != nil {
		panic("countries: embedded data: " + err.Error())
	}
	return records
}

// Lookup returns the country with the given ISO 3166-1 alpha-2 code, as PHP's country(). The code
// matches without regard to case: "NL", "nl" and "Nl" give the same country. An unknown code gives
// an error that errors.Is reports as ErrInvalidCountry. PHP builds a file path from the code, so
// country('shortlist') and country('../data/longlist') return internal files there; Lookup accepts
// country codes only.
func Lookup(code string) (Country, error) {
	i, err := countrycode.Index(code)
	if err != nil {
		return Country{}, err
	}
	if r := countryRecords[i].Load(); r != nil {
		return Country{rec: r}, nil
	}
	name := codetable.Countries[i]
	r, err := readEmbedded(countryFiles, name)
	if err != nil {
		panic("countries: embedded data for " + name + ": " + err.Error())
	}
	countryRecords[i].Store(r)
	return Country{rec: r}, nil
}

// Valid reports whether code is the ISO 3166-1 alpha-2 code of a country in the data, compared
// without regard to case as PHP's country validation rule compares it.
func Valid(code string) bool {
	_, ok := codetable.CountryIndex(code)
	return ok
}

// All returns every country with its full data, in code order: PHP's countries(true). The records
// come from the long list, as PHP's do; for five countries they differ from what Lookup returns.
func All() []Country { return countriesOf(all()) }

// Shortlist returns every country with the fields of PHP's countries(): the names, the ISO alpha-2
// and alpha-3 codes, the first calling code, the primary currency code and the emoji. The other
// getters report absent values for these records. The order is the upstream file's.
func Shortlist() []Country {
	records, err := shortlist.load("shortlist")
	if err != nil {
		panic("countries: embedded data: " + err.Error())
	}
	return countriesOf(records)
}

// countriesOf returns a fresh slice over the records, which callers may reorder or filter freely.
func countriesOf(records []*record) []Country {
	out := make([]Country, len(records))
	for i, r := range records {
		out[i] = Country{rec: r}
	}
	return out
}

// newRecord validates and wraps one country's attributes.
func newRecord(value any) (*record, error) {
	attrs, ok := value.(*attr.Object)
	if !ok {
		return nil, fmt.Errorf("%w: not a JSON object", ErrMissingAttributes)
	}
	r := &record{attrs: attrs}
	if err := r.validate(); err != nil {
		return nil, err
	}
	return r, nil
}

// readEmbedded reads and validates one country's file.
func readEmbedded(files *bundle.Files, name string) (*record, error) {
	data, err := files.Open(name + ".json")
	if err != nil {
		return nil, err
	}
	attrs, err := attr.Parse(data)
	if err != nil {
		return nil, err
	}
	return newRecord(attrs)
}

// New returns a Country built from attributes in the shapes the upstream JSON uses, as PHP's new
// Country($attributes). A record that lacks one of the six mandatory attributes (the name, the
// official name, the native name, the native official name and the ISO alpha-2 and alpha-3 codes)
// gives ErrMissingAttributes; a value that is not JSON data gives ErrInvalidValue.
func New(attrs map[string]any) (Country, error) {
	value, err := attr.FromGo(attrs)
	if err != nil {
		return Country{}, invalidValue(err)
	}
	r, err := newRecord(value)
	if err != nil {
		return Country{}, err
	}
	return Country{rec: r}, nil
}
