package flags_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
	"github.com/bowerbird-si/laravel-go-countries/flags"
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

func TestSVG(t *testing.T) {
	for _, code := range []string{"nl", "NL", "Nl"} {
		flag, err := flags.SVG(code)
		if err != nil || !strings.HasPrefix(flag, `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="600" viewBox="0 0 9 6">`) || !strings.HasSuffix(flag, "</svg>") {
			t.Errorf("SVG(%q) = %.80s…, %v", code, flag, err)
		}
	}
	for _, code := range []string{"", "xx", "usa", "nld", "longlist", "../flags/nl"} {
		if flag, err := flags.SVG(code); !errors.Is(err, countries.ErrInvalidCountry) || flag != "" {
			t.Errorf("SVG(%q) = %d bytes, %v; want ErrInvalidCountry and no document", code, len(flag), err)
		}
	}
}

// The shared fixtures carry a SHA-256 of every file of the upstream release, as PHP read it. Every
// embedded flag must be that country's file, byte for byte, and the documents must hold nothing
// that runs: the package returns them as they are, without sanitizing them.
func TestConformanceResources(t *testing.T) {
	resources := fixtures.Object(t, fixtures.Get(fixtures.Object(t, fixtures.Tree(t, fixtures.Read(t, "../testdata/conformance", "resources.json"))), "files"))
	seen := 0
	attr.Each(resources, func(path string, meta any) bool {
		if !strings.HasPrefix(path, "flags/") {
			return true // the other files are checked by their own packages
		}
		seen++
		code := strings.TrimSuffix(strings.TrimPrefix(path, "flags/"), ".svg")
		flag, err := flags.SVG(code)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return true
		}
		digest := sha256.Sum256([]byte(flag))
		entry := fixtures.Object(t, meta)
		if got, want := hex.EncodeToString(digest[:]), fixtures.Get(entry, "sha256"); got != want {
			t.Errorf("%s: the embedded flag hashes to %s, the upstream file to %s", path, got, want)
		}
		if got, want := int64(len(flag)), fixtures.Get(entry, "bytes"); got != want {
			t.Errorf("%s: the embedded flag is %d bytes, the upstream file %v", path, got, want)
		}
		lower := strings.ToLower(flag)
		if i := strings.Index(lower, "<svg"); i != 0 {
			t.Errorf("%s: the flag does not start with <svg", path)
		}
		for _, active := range []string{"<script", "onload=", "onclick=", "javascript:", "<foreignobject", "<iframe", "<embed", "<object", "<animate", "<set", "<handler", "<!doctype", "<?xml", "<entity"} {
			if strings.Contains(lower, active) {
				t.Errorf("%s: the flag holds %q", path, active)
			}
		}
		for _, ref := range references(flag) {
			if !strings.HasPrefix(ref, "#") {
				t.Errorf("%s: the flag references %q, which is not a fragment of the document", path, ref)
			}
		}
		return true
	})
	if seen != 250 {
		t.Errorf("resources.json lists %d flag files, want 250", seen)
	}
}

// references returns every href and xlink:href value of the document.
func references(svg string) []string {
	var refs []string
	for _, attribute := range []string{"href=\"", "href='"} {
		for rest := svg; ; {
			i := strings.Index(rest, attribute)
			if i < 0 {
				break
			}
			rest = rest[i+len(attribute):]
			end := strings.IndexAny(rest, "\"'")
			refs = append(refs, rest[:end])
			rest = rest[end:]
		}
	}
	return refs
}
