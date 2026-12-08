// Package divisions holds the administrative divisions (states, provinces, regions) of the
// countries in github.com/bowerbird-si/laravel-go-countries. Lookup returns one country's divisions
// by its ISO 3166-1 alpha-2 code, as PHP's Country::getDivisions() does, and Set.Get one division,
// as Country::getDivision() does.
//
// Import it only where divisions are used: it adds about 0.25 MB to the binary. The guide's page
// "Flags, boundaries and divisions" (docs/flags-geojson-divisions.md) has examples.
package divisions

import (
	"embed"
	"errors"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/bundle"
	"github.com/bowerbird-si/laravel-go-countries/internal/codetable"
	"github.com/bowerbird-si/laravel-go-countries/internal/countrycode"
	"io/fs"
	"iter"
	"slices"
	"strconv"
	"sync/atomic"
)

//go:embed data
var embedded embed.FS

var (
	files = bundle.New(embedded, "data")
	cache [len(codetable.Countries)]atomic.Pointer[Set]
)

// Lookup returns the administrative divisions of the country with the given ISO 3166-1 alpha-2
// code. PHP: Country::getDivisions().
//
// The code is compared without regard to case. An unknown code gives an error that errors.Is
// reports as countries.ErrInvalidCountry. A country without divisions, which is most of them, gives
// an empty Set and no error, where PHP returns null.
func Lookup(code string) (Set, error) {
	i, err := countrycode.Index(code)
	if err != nil {
		return Set{}, err
	}
	if set := cache[i].Load(); set != nil {
		return *set, nil
	}
	set := Set{}
	data, err := files.Open(codetable.Countries[i] + ".json")
	switch {
	case errors.Is(err, fs.ErrNotExist): // most countries have no divisions, where PHP returns null
	case err != nil:
		panic("divisions: embedded data: " + err.Error())
	default:
		value, err := attr.ParseValue(data)
		if err != nil {
			panic("divisions: embedded data: " + err.Error())
		}
		set = newSet(value)
	}
	cache[i].Store(&set)
	return set, nil
}

// Set is a country's divisions by code, in the upstream file's order. For Iceland and Panama the
// upstream file is a list, and the codes are "0", "1" and so on. The zero Set is empty. PHP:
// getDivisions() returns the array this holds, and getDivision($code) one element.
type Set struct {
	raw   any
	keys  []string
	items []Division
}

func newSet(raw any) Set {
	set := Set{raw: raw}
	attr.Each(raw, func(key string, value any) bool {
		set.keys = append(set.keys, key)
		set.items = append(set.items, newDivision(value))
		return true
	})
	return set
}

// Len returns the number of divisions. Go-only: PHP has no such method, it counts the array.
func (s Set) Len() int { return len(s.keys) }

// Codes returns the division codes in the file's order, as a fresh slice. Go-only: PHP has no such
// method; its array_keys() gives the same.
func (s Set) Codes() []string { return slices.Clone(s.keys) }

// Get returns the division with the given code, spelled exactly as in the data, and whether it
// exists. PHP: Country::getDivision($division), which compares the code case-sensitively.
func (s Set) Get(code string) (Division, bool) {
	for i, key := range s.keys {
		if key == code {
			return s.items[i], true
		}
	}
	return Division{}, false
}

// All iterates the codes and divisions in the file's order, as PHP's foreach does. Go-only.
func (s Set) All() iter.Seq2[string, Division] {
	return func(yield func(string, Division) bool) {
		for i := range s.keys {
			if !yield(s.keys[i], s.items[i]) {
				return
			}
		}
	}
}

// MarshalJSON writes the divisions as the upstream file has them: an object keyed by code, or an
// array for Iceland and Panama. An empty Set writes null. Go-only: encoding/json calls it.
func (s Set) MarshalJSON() ([]byte, error) {
	if s.raw == nil {
		return []byte("null"), nil
	}
	return attr.Marshal(s.raw)
}

// Division is one administrative division, one element of what PHP's getDivisions() returns. The
// zero value has nothing.
type Division struct {
	name     string
	altNames []string
	geo      *attr.Object
}

func newDivision(value any) Division {
	var d Division
	if entry, ok := value.(*attr.Object); ok {
		d.name = asString(entryValue(entry, "name"))
		d.altNames = attr.Strings(entryValue(entry, "alt_names"))
		d.geo, _ = entryValue(entry, "geo").(*attr.Object)
	}
	return d
}

// Name returns the division's name, PHP's name of the division. Two divisions in the upstream data
// have a null name; they return "".
func (d Division) Name() string { return d.name }

// IsZero reports whether d is the zero value, which is no division. Go-only: PHP has no such
// method.
func (d Division) IsZero() bool { return d.geo == nil && d.name == "" && d.altNames == nil }

// AltNames returns other names of the division, such as ["Alexandria", "Alexandrie"]: PHP's alt_names.
func (d Division) AltNames() []string { return slices.Clone(d.altNames) }

// Latitude returns the latitude of the division's center in degrees, such as 31.2000924, and
// whether the data has one (PHP's geo.latitude). A few divisions have no center.
func (d Division) Latitude() (float64, bool) { return d.coordinate("latitude") }

// Longitude returns the longitude of the division's center in degrees (PHP's geo.longitude), and
// whether the data has one.
func (d Division) Longitude() (float64, bool) { return d.coordinate("longitude") }

// Bounds returns the bounding box of the division: the minimum latitude, the minimum longitude,
// the maximum latitude and the maximum longitude in degrees (PHP's geo.min_latitude and the other
// three), and whether the data has all four.
func (d Division) Bounds() (minLat, minLon, maxLat, maxLon float64, ok bool) {
	if minLat, ok = d.coordinate("min_latitude"); !ok {
		return 0, 0, 0, 0, false
	}
	if minLon, ok = d.coordinate("min_longitude"); !ok {
		return 0, 0, 0, 0, false
	}
	if maxLat, ok = d.coordinate("max_latitude"); !ok {
		return 0, 0, 0, 0, false
	}
	if maxLon, ok = d.coordinate("max_longitude"); !ok {
		return 0, 0, 0, 0, false
	}
	return minLat, minLon, maxLat, maxLon, true
}

// coordinate is a coordinate of the upstream data, where most are numbers and a few in Uruguay are
// numeric strings.
func (d Division) coordinate(key string) (float64, bool) {
	if d.geo == nil {
		return 0, false
	}
	v, _ := d.geo.Get(key)
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case string:
		if f, err := strconv.ParseFloat(x, 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func entryValue(obj *attr.Object, key string) any {
	v, _ := obj.Get(key)
	return v
}
