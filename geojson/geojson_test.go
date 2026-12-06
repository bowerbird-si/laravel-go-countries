package geojson_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/geojson"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

func TestLookup(t *testing.T) {
	for _, code := range []string{"nl", "NL", "nL"} {
		data, err := geojson.Lookup(code)
		var doc struct {
			Type     string `json:"type"`
			Features []struct {
				Properties struct {
					CCA2 string `json:"cca2"`
				} `json:"properties"`
			} `json:"features"`
		}
		if err != nil || json.Unmarshal(data, &doc) != nil || doc.Type != "FeatureCollection" || len(doc.Features) == 0 || strings.ToLower(doc.Features[0].Properties.CCA2) != "nl" {
			t.Errorf("Lookup(%q) = %d bytes, %v", code, len(data), err)
		}
	}
	for _, code := range []string{"", "xx", "usa", "nld", "longlist", "../geodata/nl"} {
		if data, err := geojson.Lookup(code); !errors.Is(err, countries.ErrInvalidCountry) || data != nil {
			t.Errorf("Lookup(%q) = %d bytes, %v; want ErrInvalidCountry and no bytes", code, len(data), err)
		}
	}
	// Every call returns its own copy.
	first, _ := geojson.Lookup("nl")
	second, _ := geojson.Lookup("NL")
	if !bytes.Equal(first, second) || &first[0] == &second[0] {
		t.Error("two lookups do not return equal, independent bytes")
	}
	first[0] = 'x'
	third, _ := geojson.Lookup("nl")
	if third[0] != '{' {
		t.Error("a change to returned bytes reached the package")
	}
}

// The shared fixtures carry a SHA-256 of every file of the upstream release, as PHP read it. Every
// embedded document must be that country's file, byte for byte.
func TestConformanceResources(t *testing.T) {
	resources := fixtures.Object(t, fixtures.Get(fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, "../testdata/conformance", "resources.json"))), "files"))
	seen := 0
	attr.Each(resources, func(path string, meta any) bool {
		if !strings.HasPrefix(path, "geodata/") {
			return true // the other files are checked by their own packages
		}
		seen++
		data, err := geojson.Lookup(strings.TrimSuffix(strings.TrimPrefix(path, "geodata/"), ".json"))
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return true
		}
		if !json.Valid(data) {
			t.Errorf("%s: the embedded document is not JSON", path)
		}
		entry := fixtures.Object(t, meta)
		if got, want := fixtures.JSON(t, digest(data)), fixtures.Get(entry, "sha256"); !attr.Equal(got, want) {
			t.Errorf("%s: the embedded document hashes to %s, the upstream file to %s", path, fixtures.Show(got), fixtures.Show(want))
		}
		if got, want := int64(len(data)), fixtures.Get(entry, "bytes"); got != want {
			t.Errorf("%s: the embedded document is %d bytes, the upstream file %v", path, got, want)
		}
		return true
	})
	if seen != 250 {
		t.Errorf("resources.json lists %d GeoJSON files, want 250", seen)
	}
}
