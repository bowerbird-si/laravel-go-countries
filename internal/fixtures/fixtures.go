// Package fixtures reads the shared PHP parity fixtures for this module's tests. It is test
// support: nothing outside a test imports it.
package fixtures

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// Files that hold no cases, and the design vector whose id does not count: the owner's
// conformance/README.md states the rule.
var (
	notCases   = []string{"inventory.json", "resources.json", "manifest.json"}
	designFile = "timezones_locales.json"
)

// Read returns a fixture file.
func Read(t testing.TB, dir, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return data
}

// Lines returns the JSON lines of a .jsonl fixture.
func Lines(t testing.TB, dir, name string) [][]byte {
	t.Helper()
	var lines [][]byte
	for _, line := range bytes.Split(Read(t, dir, name), []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		t.Fatalf("fixture %s has no lines", name)
	}
	return lines
}

// Tree decodes JSON the way the port's data is shaped: objects keep their key order, an integer
// literal is an int64 and any other number a float64.
func Tree(t testing.TB, data []byte) any {
	t.Helper()
	v, err := attr.ParseValue(data)
	if err != nil {
		t.Fatalf("fixture JSON: %v\n%s", err, data)
	}
	return v
}

// JSON marshals a Go value and decodes it like Tree, so two results compare with the same rules:
// object order does not matter, list order does, and an int is not a float.
func JSON(t testing.TB, v any) any {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshalling %T: %v", v, err)
	}
	return Tree(t, data)
}

// Object returns v as an object, failing the test when it is not one.
func Object(t testing.TB, v any) *attr.Object {
	t.Helper()
	obj, ok := v.(*attr.Object)
	if !ok {
		t.Fatalf("expected a JSON object, got %s", Show(v))
	}
	return obj
}

// Get returns the value under key of an object, or nil.
func Get(obj *attr.Object, key string) any {
	v, _ := obj.Get(key)
	return v
}

// Show renders a tree for a failure message.
func Show(v any) string {
	data, err := attr.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%#v", v)
	}
	return string(data)
}

// Equal fails the test when the two trees differ, naming what was compared.
func Equal(t testing.TB, got, want any, what string) {
	t.Helper()
	if !attr.Equal(got, want) {
		t.Errorf("%s: got %s, PHP %s", what, Show(got), Show(want))
	}
}

// Go converts a tree into plain Go values, as an application would pass them to the package.
func Go(v any) any { return attr.ToGo(v) }

// CaseCount counts the cases in dir: every object with an id, but for the files that hold none and
// the design vector.
func CaseCount(t testing.TB, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	skipped := map[string]bool{}
	for _, name := range notCases {
		skipped[name] = true
	}
	count := 0
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case entry.IsDir() || skipped[name] || name == designFile:
			continue // SOURCE is not a fixture either
		case strings.HasSuffix(name, ".jsonl"):
			for _, line := range Lines(t, dir, name) {
				if _, ok := Object(t, Tree(t, line)).Get("id"); ok {
					count++
				}
			}
		case strings.HasSuffix(name, ".json"):
			count += countIDs(Tree(t, Read(t, dir, name)))
		}
	}
	return count
}

// countIDs counts the objects with an id anywhere in a tree.
func countIDs(v any) int {
	n := 0
	switch x := v.(type) {
	case *attr.Object:
		if _, ok := x.Get("id"); ok {
			return 1
		}
		attr.Each(x, func(_ string, item any) bool {
			n += countIDs(item)
			return true
		})
	case []any:
		for _, item := range x {
			n += countIDs(item)
		}
	}
	return n
}
