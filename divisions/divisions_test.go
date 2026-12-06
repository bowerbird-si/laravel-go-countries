package divisions_test

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/divisions"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

const fixturesDir = "../testdata/conformance"

func text(v any) string {
	s, _ := v.(string)
	return s
}

// textList is a list of strings, or of the indexes PHP gives a list-shaped file.
func textList(t *testing.T, v any) []string {
	t.Helper()
	list, ok := v.([]any)
	if !ok {
		t.Fatalf("expected a list, got %s", fixtures.Show(v))
	}
	out := make([]string, len(list))
	for i, item := range list {
		switch x := item.(type) {
		case string:
			out[i] = x
		case int64:
			out[i] = strconv.FormatInt(x, 10)
		default:
			t.Fatalf("expected a string or an index, got %s", fixtures.Show(item))
		}
	}
	return out
}

// view is a division as PHP's array shows it: name, alt_names and the six geo coordinates.
func view(d divisions.Division) map[string]any {
	var name any
	if d.Name() != "" {
		name = d.Name()
	}
	alt := make([]any, len(d.AltNames()))
	for i, altName := range d.AltNames() {
		alt[i] = altName
	}
	geo := map[string]any{}
	put := func(key string, value float64, ok bool) {
		if ok {
			geo[key] = value
		} else {
			geo[key] = nil
		}
	}
	lat, hasLat := d.Latitude()
	lon, hasLon := d.Longitude()
	put("latitude", lat, hasLat)
	put("longitude", lon, hasLon)
	minLat, minLon, maxLat, maxLon, hasBounds := d.Bounds()
	put("min_latitude", minLat, hasBounds)
	put("min_longitude", minLon, hasBounds)
	put("max_latitude", maxLat, hasBounds)
	put("max_longitude", maxLon, hasBounds)
	return map[string]any{"name": name, "alt_names": alt, "geo": geo}
}

// divisionExpect is PHP's division, or null when PHP found none, with every coordinate a float:
// a few of the upstream's are numeric strings, which the port parses.
func divisionExpect(t *testing.T, v any) any {
	t.Helper()
	if v == nil {
		return nil
	}
	division := fixtures.Object(t, v)
	geo := attr.New()
	attr.Each(fixtures.Object(t, fixtures.Get(division, "geo")), func(key string, value any) bool {
		if s, ok := value.(string); ok {
			var f float64
			if err := json.Unmarshal([]byte(s), &f); err != nil {
				t.Fatalf("coordinate %s is %q: %v", key, s, err)
			}
			value = f
		}
		geo.Set(key, value)
		return true
	})
	out := attr.New()
	out.Set("name", fixtures.Get(division, "name"))
	out.Set("alt_names", fixtures.Get(division, "alt_names"))
	out.Set("geo", geo)
	return floats(out)
}

// divisionGot is the port's division, or null when there is none, with every number a float.
func divisionGot(t *testing.T, d divisions.Division, found bool) any {
	t.Helper()
	if !found {
		return nil
	}
	return floats(fixtures.JSON(t, view(d)))
}

// floats returns the tree with every number as a float.
func floats(v any) any {
	switch x := v.(type) {
	case int64:
		return float64(x)
	case *attr.Object:
		out := attr.New()
		attr.Each(x, func(key string, item any) bool {
			out.Set(key, floats(item))
			return true
		})
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = floats(item)
		}
		return out
	}
	return v
}

// The shared fixtures hold what PHP's getDivisions() and getDivision() return for the countries
// whose files have a twist: a list instead of an object, a null name, or string coordinates.
func TestConformanceDivisions(t *testing.T) {
	doc := fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, fixturesDir, "country.json")))
	cases, _ := fixtures.Get(doc, "divisions").([]any)
	for _, item := range cases {
		c := fixtures.Object(t, item)
		id := text(fixtures.Get(c, "id"))
		t.Run(id, func(t *testing.T) {
			code := strings.ToLower(strings.TrimPrefix(id, "country-divisions-"))
			set, err := divisions.Lookup(code)
			if err != nil {
				t.Fatal(err)
			}
			keys := textList(t, fixtures.Get(c, "keys"))
			if got := set.Codes(); !slices.Equal(got, keys) {
				t.Fatalf("codes = %v, PHP %v", got, keys)
			}
			var nullNames []string
			for _, key := range keys {
				if division, _ := set.Get(key); division.Name() == "" {
					nullNames = append(nullNames, key)
				}
			}
			if want := textList(t, fixtures.Get(c, "null-name-keys")); !slices.Equal(nullNames, want) {
				t.Errorf("divisions without a name: Go %v, PHP %v", nullNames, want)
			}
			if len(keys) > 0 {
				// getDivision() compares the code case-sensitively; "0" is a code for a list-shaped file.
				for _, probe := range []struct{ key, field, what string }{
					{keys[0], "first", "the first division"},
					{strings.ToLower(keys[0]), "lowercase-first-key", "getDivision with a lowercased code"},
				} {
					division, found := set.Get(probe.key)
					fixtures.Equal(t, divisionGot(t, division, found), divisionExpect(t, fixtures.Get(c, probe.field)), probe.what)
				}
			}
			// $divisions[0] exists for a list-shaped file only; the other files have letter codes.
			byIndex, found := set.Get("0")
			fixtures.Equal(t, divisionGot(t, byIndex, found), divisionExpect(t, fixtures.Get(c, "index-0")), "the division at index 0")
			if division, found := set.Get("NOPE"); found || !division.IsZero() {
				t.Errorf("Get(%q) found %v; PHP returns null", "NOPE", division)
			}
		})
	}
}

func TestLookup(t *testing.T) {
	for _, code := range []string{"eg", "EG", "Eg"} {
		set, err := divisions.Lookup(code)
		if err != nil || set.Len() != 27 {
			t.Errorf("Lookup(%q) = %d divisions, %v; want Egypt's 27", code, set.Len(), err)
		}
	}
	for _, code := range []string{"", "xx", "usa", "longlist", "../divisions/eg"} {
		set, err := divisions.Lookup(code)
		if !errors.Is(err, countries.ErrInvalidCountry) || set.Len() != 0 {
			t.Errorf("Lookup(%q) = %v, %v; want ErrInvalidCountry and an empty set", code, set, err)
		}
	}
	// Egypt's first division is the one the upstream README documents.
	eg, _ := divisions.Lookup("eg")
	alx, ok := eg.Get("ALX")
	if !ok {
		t.Fatal("Egypt has no division ALX")
	}
	if alx.Name() != "Al Iskandariyah" || !slices.Equal(alx.AltNames(), []string{"El Iskandariya", "al-Iskandariyah", "al-Iskandarīyah", "Alexandria", "Alexandrie", "Alexandria"}) {
		t.Errorf("ALX = %q %v", alx.Name(), alx.AltNames())
	}
	if lat, ok := alx.Latitude(); !ok || lat != 31.2000924 {
		t.Errorf("ALX latitude = %v, %v", lat, ok)
	}
	if lon, ok := alx.Longitude(); !ok || lon != 29.9187387 {
		t.Errorf("ALX longitude = %v, %v", lon, ok)
	}
	if minLat, minLon, maxLat, maxLon, ok := alx.Bounds(); !ok || minLat != 31.1173177 || minLon != 29.8233701 || maxLat != 31.330904 || maxLon != 30.0864016 {
		t.Errorf("ALX bounds = %v %v %v %v, %v", minLat, minLon, maxLat, maxLon, ok)
	}
	if _, ok := eg.Get("alx"); ok {
		t.Error(`Get("alx") found a division: PHP compares division codes case-sensitively`)
	}
	// Iceland's file is a list: its codes are the indexes.
	is, _ := divisions.Lookup("is")
	if got, want := is.Codes(), []string{"0", "1", "2", "3", "4", "5", "6", "7", "8"}; !slices.Equal(got, want) {
		t.Errorf("Iceland's division codes = %v, want %v", got, want)
	}
	if reykjavik, _ := is.Get("0"); reykjavik.Name() != "Reykjavík" {
		t.Errorf("Iceland's first division = %q", reykjavik.Name())
	}
	// A country without a divisions file gives an empty set, where PHP returns null.
	for _, c := range countries.All() {
		set, err := divisions.Lookup(c.Alpha2())
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(set)
		listShaped := c.Alpha2() == "IS" || c.Alpha2() == "PA"
		switch {
		case set.Len() == 0 && string(data) != "null":
			t.Errorf("%s has no divisions but marshals to %s", c.Alpha2(), data)
		case set.Len() > 0 && listShaped && !strings.HasPrefix(string(data), "["):
			t.Errorf("%s's divisions marshal to %.20s, want the upstream's array", c.Alpha2(), data)
		case set.Len() > 0 && !listShaped && !strings.HasPrefix(string(data), "{"):
			t.Errorf("%s's divisions marshal to %.20s, want an object keyed by code", c.Alpha2(), data)
		}
	}
	// Returned slices are copies.
	codes := eg.Codes()
	codes[0] = "changed"
	names := alx.AltNames()
	names[0] = "changed"
	fresh, _ := eg.Get("ALX")
	if eg.Codes()[0] != "ALX" || fresh.AltNames()[0] != "El Iskandariya" {
		t.Error("Codes or AltNames returned the set's own slice")
	}
	if (divisions.Set{}).Len() != 0 || (divisions.Division{}).Name() != "" || (divisions.Division{}).AltNames() != nil {
		t.Error("the zero values are not empty")
	}
	if _, ok := (divisions.Division{}).Latitude(); ok {
		t.Error("the zero division has a latitude")
	}
	if _, _, _, _, ok := (divisions.Division{}).Bounds(); ok {
		t.Error("the zero division has bounds")
	}
	count := 0
	for code, d := range eg.All() {
		if d.Name() == "" {
			t.Errorf("Egypt's division %s has no name", code)
		}
		count++
	}
	if count != 27 {
		t.Errorf("All visited %d divisions", count)
	}
}
