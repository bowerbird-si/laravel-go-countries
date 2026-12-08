package countries

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

// The shared fixtures hold what PHP's CountryLoader::get() returns for a path against a target that
// mixes lists, objects, nulls, a "" key, a "0" key and wildcards. Each path is a case.
func TestConformanceLoaderGet(t *testing.T) {
	doc := fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, fixturesDir, "loader_get.json")))
	target := fixtures.Get(doc, "target")
	cases, ok := fixtures.Get(doc, "cases").([]any)
	if !ok {
		t.Fatalf("loader_get.json has no cases list: %s", fixtures.Show(fixtures.Get(doc, "cases")))
	}
	for _, item := range cases {
		c := fixtures.Object(t, item)
		id, _ := fixtures.Get(c, "id").(string)
		value := fixtures.Object(t, fixtures.Get(c, "value"))
		t.Run(id, func(t *testing.T) {
			got, found := loaderLookup(target, loaderSegments(t, fixtures.Get(value, "key")))
			// PHP's default comes back for a path that is not there; a null the target holds is a value.
			withDefault, _ := fixtures.Get(value, "with-default").(string)
			if missing := withDefault == "DEFAULT"; missing == found {
				t.Fatalf("%s: found = %v, PHP %s", fixtures.Show(fixtures.Get(value, "key")), found, map[bool]string{true: "found a value", false: "returned the default"}[!missing])
			}
			if !found {
				return
			}
			fixtures.Equal(t, got, fixtures.Get(value, "value"), "loaderLookup")
		})
	}
}

func TestAddPathBytes(t *testing.T) {
	for _, test := range []struct {
		name          string
		used, segment int
		want          int
		ok            bool
	}{
		{"exact limit", 1, maxPathBytes - 1, maxPathBytes, true},
		{"over limit", 1, maxPathBytes, 0, false},
		{"empty segment after extra dot", maxPathBytes + 1, 0, 0, false},
		{"would overflow int", 1, math.MaxInt, 0, false},
	} {
		if got, ok := addPathBytes(test.used, test.segment); got != test.want || ok != test.ok {
			t.Errorf("%s: addPathBytes(%d, %d) = %d, %t; want %d, %t", test.name, test.used, test.segment, got, ok, test.want, test.ok)
		}
	}
}

func TestLoaderThreeWildcards(t *testing.T) {
	target := fixtures.Tree(t, []byte(`[
		{"children":[[{"id":"a"},{}],null,[{"id":"b"}]]},
		{"children":false},
		{"children":{"group":[{"id":"c"}]}},
		{"children":[]}
	]`))
	got, found := loaderLookup(target, []string{"*", "children", "*", "*", "id"})
	if !found {
		t.Fatal("expected a wildcard result")
	}
	fixtures.Equal(t, got, []any{"a", nil, "b", "c"}, "ordered leaves")
}

// loaderSegments is the key as PHP received it: a null, a dotted string, or an array of segments.
func loaderSegments(t *testing.T, key any) []string {
	t.Helper()
	switch k := key.(type) {
	case nil:
		return nil
	case string:
		return strings.Split(k, ".")
	case []any:
		segments := make([]string, len(k))
		for i, segment := range k {
			switch s := segment.(type) {
			case string:
				segments[i] = s
			case int64:
				segments[i] = strconv.FormatInt(s, 10)
			default:
				t.Fatalf("loader_get.json: a key segment is %s", fixtures.Show(segment))
			}
		}
		return segments
	}
	t.Fatalf("loader_get.json: a key is %s", fixtures.Show(key))
	return nil
}

// The shared fixtures carry a SHA-256 of every file of the upstream release, as PHP read it. The
// embedded core data and translations must be those files, byte for byte.
func TestConformanceResources(t *testing.T) {
	resources := fixtures.Object(t, fixtures.Get(fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, fixturesDir, "resources.json"))), "files"))
	const scope = 2 + 250 + 250 // longlist, shortlist, 250 country files, 250 translation files
	seen := map[string]bool{}
	attr.Each(resources, func(path string, meta any) bool {
		if !strings.HasPrefix(path, "data/") && !strings.HasPrefix(path, "translations/") {
			return true // flags, GeoJSON and divisions are checked by their own packages
		}
		seen[path] = true
		name := path[strings.LastIndex(path, "/")+1:] // a bundle's entries are named after their files
		bundle := countryFiles
		switch {
		case name == "longlist.json", name == "shortlist.json":
			bundle = listFiles
		case strings.HasPrefix(path, "translations/"):
			bundle = translationFiles
		}
		data, err := bundle.Open(name)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return true
		}
		digest := sha256.Sum256(data)
		entry := fixtures.Object(t, meta)
		if got, want := hex.EncodeToString(digest[:]), fixtures.Get(entry, "sha256"); got != want {
			t.Errorf("%s: embedded file hashes to %s, the upstream file to %s", path, got, want)
		}
		if got, want := int64(len(data)), fixtures.Get(entry, "bytes"); got != want {
			t.Errorf("%s: embedded file is %d bytes, the upstream file %v", path, got, want)
		}
		return true
	})
	if len(seen) != scope {
		t.Errorf("resources.json lists %d data and translation files, want %d", len(seen), scope)
	}
	if names := countryFiles.Names(); len(names) != 250 {
		t.Errorf("%d country files are embedded, want 250", len(names))
	}
	if names := translationFiles.Names(); len(names) != 250 {
		t.Errorf("%d translation files are embedded, want 250", len(names))
	}
}
