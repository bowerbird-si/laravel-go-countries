package divisions

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

// The shared fixtures carry a SHA-256 of every file of the upstream release, as PHP read it. The
// embedded division files must be those files, byte for byte.
func TestConformanceResources(t *testing.T) {
	resources := fixtures.Object(t, fixtures.Get(fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, "../testdata/conformance", "resources.json"))), "files"))
	seen := 0
	attr.Each(resources, func(path string, meta any) bool {
		if !strings.HasPrefix(path, "divisions/") {
			return true // the other files are checked by their own packages
		}
		seen++
		data, err := files.Open(strings.TrimPrefix(path, "divisions/"))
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
	if seen != 198 || len(files.Names()) != 198 {
		t.Errorf("resources.json lists %d division files and %d are embedded, want 198", seen, len(files.Names()))
	}
}
