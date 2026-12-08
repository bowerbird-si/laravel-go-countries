package countries_test

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// The fuzz targets feed arbitrary input to everything an application may pass to the package from
// outside. They must never panic and must keep their word: a country that was built marshals back, a
// lookup that succeeds is valid, and Where returns exactly the countries whose record satisfies the
// comparison. The seed corpora are in testdata/fuzz/<target>.

// recordSeeds are JSON documents around the constructor's checks.
var recordSeeds = [][]byte{
	[]byte(`{}`), []byte(`null`), []byte(`[]`), []byte(`{"capital":1}`),
	[]byte(`{"name":{"common":"A","official":"B","native":{"eng":{"common":"A","official":"B"}}},"iso_3166_1_alpha2":"ZZ","iso_3166_1_alpha3":"ZZZ"}`),
	[]byte(`{"name":{"common":"A","official":"B","native":{"eng":{"common":"A","official":"B"}}},"iso_3166_1_alpha2":123,"iso_3166_1_alpha3":"ZZZ"}`),
	[]byte(`{"currency":[{"iso_4217_code":"USD"}],"calling_code":{"a":"1"},"languages.":"x"}`),
	[]byte(`{"currency":{},"currency.":[],"languages.":"x","name.native.0.common":"flat"}`),
	[]byte(`{"a":` + strings.Repeat("[", 40) + strings.Repeat("]", 40) + `}`),
	[]byte(`{"a":"` + strings.Repeat("x", 70000) + `"}`),
}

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
	f.Add(record)
	for _, seed := range recordSeeds {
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
		exercise(t, c)
		// A country near the parser's limit is not read back: its JSON can be a few bytes longer
		// than the text it came from.
		out := mustJSON(t, c)
		if len(out) > attr.MaxInput-1024 {
			return
		}
		var back countries.Country
		if err := json.Unmarshal(out, &back); err != nil {
			t.Fatalf("a country's own JSON does not decode again: %v", err)
		}
	})
}

// FuzzRecord feeds arbitrary JSON to New and With as Go values, the way an application that decoded
// the JSON itself passes them.
func FuzzRecord(f *testing.F) {
	for _, seed := range recordSeeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		value, err := attr.ParseValue(data)
		if err != nil {
			return // not JSON data the package can hold
		}
		attrs, ok := attr.ToGo(value).(map[string]any)
		if !ok {
			return
		}
		c, err := countries.New(attrs)
		if err != nil {
			if !errors.Is(err, countries.ErrMissingAttributes) && !errors.Is(err, countries.ErrInvalidValue) {
				t.Fatalf("New gave an error of another kind: %v", err)
			}
		} else {
			exercise(t, c)
		}
		eg, _ := countries.Lookup("eg")
		for key, value := range attrs {
			set, err := eg.With(key, value)
			if err != nil {
				if !errors.Is(err, countries.ErrMissingAttributes) && !errors.Is(err, countries.ErrInvalidValue) {
					t.Fatalf("With(%q) gave an error of another kind: %v", key, err)
				}
				continue
			}
			exercise(t, set)
		}
	})
}

// exercise reads the getters that build maps and records of a country that was built, and
// marshals it.
func exercise(t *testing.T, c countries.Country) {
	t.Helper()
	c.Name()
	c.Currency()
	c.Extra().VATRates()
	c.Languages()
	c.Currencies()
	c.NativeNames()
	c.Translations()
	c.Dialling()
	if _, err := json.Marshal(c); err != nil {
		t.Fatalf("a country that was built does not marshal: %v", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// whereSeeds are a path with "|" between its segments, an operator and a JSON value.
var whereSeeds = [][3]string{
	{"capital", "=", `"Cairo"`}, {"geo|*", "===", `null`}, {"currency|*|iso_4217_code", "=", `["EGP"]`},
	{"", "=", "1"}, {"geo", "LIKE", "{}"}, {"dialling|calling_code", "===", `{"0":"20"}`},
	{"currency|*|*", "=", "1"}, {"geo|area", ">", `[1]`},
	// A path past the byte limit in one segment and spread over many, and an operator past the clip.
	{strings.Repeat("a", 600), "=", "1"}, {"capital", strings.Repeat("L", 100), "1"},
	{"a|b|c|d|e|f|g|h|i|j|k|l|m|n|o|p|q|r|s|t|u|v|w|x|y|z|aa|bb|cc|dd|ee", "=", "1"},
}

// FuzzWhere feeds arbitrary paths, operators and JSON values to Where.
func FuzzWhere(f *testing.F) {
	for _, seed := range whereSeeds {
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
		checkWhere(t, found, strings.Split(path, "."), operator, value)
	})
}

// FuzzWherePath feeds the same input to WherePath, with "|" between the segments so that a segment
// may hold a dot, a star or nothing.
func FuzzWherePath(f *testing.F) {
	for _, seed := range whereSeeds {
		f.Add(seed[0], seed[1], []byte(seed[2]))
	}
	f.Fuzz(func(t *testing.T, joined, operator string, value []byte) {
		segments := strings.Split(joined, "|")
		found, err := countries.WherePath(segments, operator, json.RawMessage(value))
		if err != nil {
			if !errors.Is(err, countries.ErrInvalidOperator) && !errors.Is(err, countries.ErrInvalidPath) && !errors.Is(err, countries.ErrInvalidValue) {
				t.Fatalf("an error of another kind: %v", err)
			}
			return
		}
		checkWhere(t, found, segments, operator, value)
	})
}

// checkWhere holds Where to its word: it returns the countries of the long list whose record
// satisfies the comparison, in the list's order, and no others.
func checkWhere(t *testing.T, found []countries.Country, segments []string, operator string, value []byte) {
	t.Helper()
	next := 0
	for _, c := range countries.All() {
		matches, err := countries.WhereMatch(countries.WhereGet(c, segments), json.RawMessage(value), operator)
		if err != nil {
			t.Fatalf("the comparison failed for a value Where accepted: %v", err)
		}
		if !matches {
			continue
		}
		if next == len(found) || found[next].Alpha2() != c.Alpha2() {
			t.Fatalf("Where(%q %s …) skipped %q, whose record satisfies the comparison", strings.Join(segments, "."), operator, c.Alpha2())
		}
		next++
	}
	if next != len(found) {
		t.Fatalf("Where(%q %s …) returned %d countries, %d of which satisfy the comparison", strings.Join(segments, "."), operator, len(found), next)
	}
}

// jsonNumberGrammar is JSON's number grammar, written for this file alone: the package reads a
// json.Number by its own state machine, and FuzzNumber holds the two to each other.
var jsonNumberGrammar = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// jsonNumberOracle is what the package is to read from a json.Number: nothing for a literal outside
// JSON's grammar or beyond the range of a double, an int64 for an integer literal and a float64
// otherwise, as PHP's json_decode tells them apart.
func jsonNumberOracle(literal string) (any, bool) {
	if !jsonNumberGrammar.MatchString(literal) {
		return nil, false
	}
	if !strings.ContainsAny(literal, ".eE") {
		if i, err := strconv.ParseInt(literal, 10, 64); err == nil {
			return i, true
		}
	}
	f, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return nil, false
	}
	return f, true
}

// checkNumber fails when an entry point's answer to a json.Number is not the oracle's: a literal
// that is no number accepted, one refused, or an error of another kind than ErrInvalidValue.
func checkNumber(t *testing.T, entry, literal string, err error, valid bool) {
	t.Helper()
	switch {
	case !valid && err == nil:
		t.Fatalf("%s accepted json.Number(%q), which is no JSON number in the range of a double", entry, literal)
	case valid && err != nil:
		t.Fatalf("%s refused json.Number(%q): %v", entry, literal, err)
	case err != nil && !errors.Is(err, countries.ErrInvalidValue):
		t.Fatalf("%s gave an error of another kind for json.Number(%q): %v", entry, literal, err)
	}
}

// FuzzNumber feeds arbitrary text as a json.Number, the Go value an application's own decoder may
// hand over, to With, New and Where. Each accepts exactly the literals an oracle written for this
// file accepts, JSON's grammar within the range of a double, and keeps the number the oracle reads.
// A record built with one marshals.
func FuzzNumber(f *testing.F) {
	for _, seed := range []string{
		"0", "1", "-0", "1002450", "1.5", "1e5", "1E+5", "1e-5", "0.0", "1e309", "1e-400", "9007199254740993",
		"9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809",
		"+1", "01", "1_000", "0x1p0", "NaN", "Inf", "-Infinity", "", "1.", ".5", "1e", "1e+", "--1", "-",
		" 1", "1 ", "1\n", "0\n", "1.5e", "1002450.0", "1.00245e6",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, literal string) {
		if len(literal) > 1<<16 {
			return // the seed space is the grammar, not the length
		}
		want, valid := jsonNumberOracle(literal)
		number := json.Number(literal)
		eg, _ := countries.Lookup("eg")
		set, err := eg.With("geo.area", number)
		checkNumber(t, "With", literal, err, valid)
		attrs := eg.Attributes()
		attrs["geo.area"] = number
		_, err = countries.New(attrs)
		checkNumber(t, "New", literal, err, valid)
		found, err := countries.Where("geo.area", "===", number)
		checkNumber(t, "Where", literal, err, valid)
		if !valid {
			return
		}
		if v, _ := set.Get("geo.area"); v != want {
			t.Fatalf("With kept json.Number(%q) as %T %v, want %T %v", literal, v, v, want, want)
		}
		if _, err := json.Marshal(set); err != nil {
			t.Fatalf("a country set with json.Number(%q) does not marshal: %v", literal, err)
		}
		for _, c := range found {
			if v, _ := c.Get("geo.area"); v != want {
				t.Fatalf("Where === json.Number(%q) matched %s, whose area is %#v", literal, c.Alpha2(), v)
			}
		}
		if want == any(int64(1002450)) && (len(found) != 1 || found[0].Alpha2() != "EG") {
			t.Fatalf("Where === json.Number(%q) found %d countries, want Egypt", literal, len(found))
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
