package countries_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
)

// The fuzz targets feed arbitrary input to everything an application may pass to the package from
// outside. They must never panic and must keep their word: a country that was built marshals back, a
// lookup that succeeds is valid, and Where returns only countries it holds. The seed corpora are in
// testdata/fuzz/<target>.

// FuzzUnmarshalJSON feeds arbitrary bytes to Country's JSON decoder.
func FuzzUnmarshalJSON(f *testing.F) {
	eg, err := countries.Lookup("eg")
	if err != nil {
		f.Fatal(err)
	}
	record, err := json.Marshal(eg)
	if err != nil {
		f.Fatal(err)
	}
	for _, seed := range [][]byte{
		record, []byte(`{}`), []byte(`null`), []byte(`[]`), []byte(`{"capital":1}`),
		[]byte(`{"name":{"common":"A","official":"B","native":{"eng":{"common":"A","official":"B"}}},"iso_3166_1_alpha2":"ZZ","iso_3166_1_alpha3":"ZZZ"}`),
		[]byte(`{"name":{"common":"A","official":"B","native":{"eng":{"common":"A","official":"B"}}},"iso_3166_1_alpha2":123,"iso_3166_1_alpha3":"ZZZ"}`),
		[]byte(`{"currency":[{"iso_4217_code":"USD"}],"calling_code":{"a":"1"},"languages.":"x"}`),
		[]byte(`{"a":` + strings.Repeat("[", 40) + strings.Repeat("]", 40) + `}`),
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var c countries.Country
		if err := json.Unmarshal(data, &c); err != nil {
			// encoding/json rejects malformed JSON before the package sees it; valid JSON that is
			// not a country record gives one of the package's two errors.
			if json.Valid(data) && !errors.Is(err, countries.ErrMissingAttributes) && !errors.Is(err, countries.ErrInvalidValue) {
				t.Fatalf("an error of another kind: %v", err)
			}
			return
		}
		c.Name()
		c.Currency()
		c.Extra().VATRates()
		out, err := json.Marshal(c)
		if err != nil {
			t.Fatalf("a country that was built does not marshal: %v", err)
		}
		var back countries.Country
		if err := json.Unmarshal(out, &back); err != nil {
			t.Fatalf("a country's own JSON does not decode again: %v", err)
		}
	})
}

// FuzzWhere feeds arbitrary paths, operators and JSON values to Where.
func FuzzWhere(f *testing.F) {
	for _, seed := range [][3]string{
		{"capital", "=", `"Cairo"`}, {"geo.*", "===", `null`}, {"currency.*.iso_4217_code", "=", `["EGP"]`},
		{"", "=", "1"}, {"geo", "LIKE", "{}"}, {"dialling.calling_code", "===", `{"0":"20"}`},
		{"currency.*.*", "=", "1"}, {"geo.area", ">", `[1]`},
	} {
		f.Add(seed[0], seed[1], []byte(seed[2]))
	}
	f.Fuzz(func(t *testing.T, path, operator string, value []byte) {
		found, err := countries.Where(path, operator, json.RawMessage(value))
		if err != nil {
			if !errors.Is(err, countries.ErrInvalidOperator) && !errors.Is(err, countries.ErrInvalidPath) && !errors.Is(err, countries.ErrInvalidValue) {
				t.Fatalf("an error of another kind: %v", err)
			}
			return
		}
		if !slices.IsSortedFunc(found, func(a, b countries.Country) int { return strings.Compare(a.Alpha2(), b.Alpha2()) }) {
			t.Error("Where did not keep the order of the long list")
		}
		for _, c := range found {
			if c.IsZero() {
				t.Fatal("Where returned the zero country")
			}
		}
	})
}

// FuzzLookup feeds arbitrary codes to the lookups: a code that finds a country is a valid code and
// finds the same country's assets, and one that does not is reported, never answered with another
// country.
func FuzzLookup(f *testing.F) {
	for _, seed := range []string{"eg", "EG", "eG", "nl", "../nl", "longlist", "", "\x00", "İT", "ßp", "\u212AE", "🇪🇬", strings.Repeat("a", 600)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, code string) {
		c, err := countries.Lookup(code)
		if err != nil {
			if !errors.Is(err, countries.ErrInvalidCountry) {
				t.Fatalf("an error of another kind: %v", err)
			}
			if countries.Valid(code) {
				t.Fatalf("Lookup(%q) failed but Valid says it is a code", code)
			}
			if _, err := flags.SVG(code); !errors.Is(err, countries.ErrInvalidCountry) {
				t.Fatalf("flags.SVG(%q) = %v, want ErrInvalidCountry", code, err)
			}
			if _, err := geojson.Lookup(code); !errors.Is(err, countries.ErrInvalidCountry) {
				t.Fatalf("geojson.Lookup(%q) = %v, want ErrInvalidCountry", code, err)
			}
			if _, err := divisions.Lookup(code); !errors.Is(err, countries.ErrInvalidCountry) {
				t.Fatalf("divisions.Lookup(%q) = %v, want ErrInvalidCountry", code, err)
			}
			return
		}
		if !countries.Valid(code) || !strings.EqualFold(c.Alpha2(), code) || c.IsZero() {
			t.Fatalf("Lookup(%q) = %q, Valid %v", code, c.Alpha2(), countries.Valid(code))
		}
		if _, err := flags.SVG(code); err != nil {
			t.Fatalf("flags.SVG(%q): %v for a country that exists", code, err)
		}
		if _, err := geojson.Lookup(code); err != nil {
			t.Fatalf("geojson.Lookup(%q): %v for a country that exists", code, err)
		}
		if _, err := divisions.Lookup(code); err != nil {
			t.Fatalf("divisions.Lookup(%q): %v for a country that exists", code, err)
		}
	})
}
