// Command gen builds the embedded data and the generated tables of this module.
//
// It reads a checkout of rinvex/countries at the release pinned in parity.toml and the shared PHP
// fixtures (for the timezone and locale tables), and writes:
//
//   - data/, flags/data/, geojson/data/ and divisions/data/: every upstream resource file, gzipped
//     on its own so a lookup decompresses one country;
//   - internal/codetable/codetable_gen.go: the country and currency codes;
//   - zones_gen.go: the timezones and locales of each country.
//
// Run it from the module root:
//
//	COUNTRIES_UPSTREAM=/path/to/rinvex-countries go run ./internal/gen
//	go run ./internal/gen -check   # fails when the committed files are not what gen would write
//
// The gzip output depends on Go's compress/flate; regenerate every file with one Go release.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

const (
	upstreamPackage = "rinvex/countries"
	upstreamVersion = "v9.1.0"
	upstreamCommit  = "7ece458023997be0a1ea2b547b3919818b70a6c1"
	upstreamURL     = "https://github.com/rinvex/countries"
)

// managedDirs hold generated files only: gen removes any other file in them.
var managedDirs = []string{"data", "data/lists", "data/countries", "data/translations", "flags/data", "geojson/data", "divisions/data"}

func main() {
	upstream := flag.String("upstream", os.Getenv("COUNTRIES_UPSTREAM"), "checkout of "+upstreamPackage+" "+upstreamVersion+" (default: $COUNTRIES_UPSTREAM)")
	fixtures := flag.String("fixtures", "testdata/conformance", "the shared PHP fixtures, for the timezone and locale tables")
	check := flag.Bool("check", false, "compare the committed files with what gen would write, and write nothing")
	flag.Parse()
	if *upstream == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*upstream, *fixtures, *check); err != nil {
		fmt.Fprintln(os.Stderr, "gen: "+err.Error())
		os.Exit(1)
	}
}

func run(upstream, fixtures string, check bool) error {
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	commit, err := verifyUpstream(upstream)
	if err != nil {
		return err
	}
	src = source{dir: upstream, commit: commit}
	outputs, err := generate(upstream, fixtures)
	if err != nil {
		return err
	}
	if check {
		return checkOutputs(root, outputs)
	}
	return writeOutputs(root, outputs)
}

func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found above the working directory; run gen from the module root")
		}
		dir = parent
	}
}

// verifyUpstream checks that the checkout is the pinned release: by its commit when it is a git
// checkout, and by the first version heading of its changelog otherwise. It returns the commit
// it verified, or nothing for a checkout without Git metadata.
func verifyUpstream(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, "resources", "data", "longlist.json")); err != nil {
		return "", fmt.Errorf("%s is not a checkout of %s: no resources/data/longlist.json", dir, upstreamPackage)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
		out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
		if err != nil {
			return "", fmt.Errorf("git rev-parse HEAD in %s: %w", dir, err)
		}
		if commit := strings.TrimSpace(string(out)); commit != upstreamCommit {
			return "", fmt.Errorf("%s is at commit %s, but the pinned release %s is %s", dir, commit, upstreamVersion, upstreamCommit)
		}
		return upstreamCommit, nil
	}
	changelog, err := os.ReadFile(filepath.Join(dir, "CHANGELOG.md"))
	if err != nil {
		return "", fmt.Errorf("%s has no git metadata and no CHANGELOG.md, so its version can't be checked", dir)
	}
	for _, line := range strings.Split(string(changelog), "\n") {
		if strings.HasPrefix(line, "## ") {
			if strings.Contains(line, upstreamVersion) {
				return "", nil
			}
			return "", fmt.Errorf("%s's newest changelog entry is %q, not %s", dir, strings.TrimSpace(line), upstreamVersion)
		}
	}
	return "", fmt.Errorf("%s's CHANGELOG.md has no version heading", dir)
}

// src is where generate reads the upstream's files.
var src source

// source reads the upstream's files from the commit that was verified when the checkout has Git
// metadata, and from the directory otherwise. A working tree can differ from its HEAD, and a
// symlink in it can lead out of the checkout; a Git object can do neither.
type source struct {
	dir    string
	commit string // "" reads the directory
}

// readFile returns the bytes of path.
func (s source) readFile(path string) ([]byte, error) {
	if s.commit == "" {
		return os.ReadFile(path)
	}
	name, err := filepath.Rel(s.dir, path)
	if err != nil {
		return nil, err
	}
	out, err := exec.Command("git", "-C", s.dir, "show", s.commit+":"+filepath.ToSlash(name)).Output()
	if err != nil {
		return nil, fmt.Errorf("git show %s:%s: %w", s.commit[:12], name, err)
	}
	return out, nil
}

// list returns the names in dir, sorted as Git lists them.
func (s source) list(dir string) ([]string, error) {
	if s.commit == "" {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		names := make([]string, len(entries))
		for i, entry := range entries {
			names[i] = entry.Name()
		}
		return names, nil
	}
	name, err := filepath.Rel(s.dir, dir)
	if err != nil {
		return nil, err
	}
	out, err := exec.Command("git", "-C", s.dir, "ls-tree", "--name-only", s.commit+":"+filepath.ToSlash(name)).Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-tree %s:%s: %w", s.commit[:12], name, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

type output struct {
	path string
	data []byte
}

func generate(upstream, fixtures string) ([]output, error) {
	res := filepath.Join(upstream, "resources")
	var outputs []output
	add := func(path string, data []byte) {
		outputs = append(outputs, output{path: path, data: data})
	}

	longlist, err := readJSON(filepath.Join(res, "data", "longlist.json"))
	if err != nil {
		return nil, err
	}
	shortlist, err := readJSON(filepath.Join(res, "data", "shortlist.json"))
	if err != nil {
		return nil, err
	}
	codes := longlist.Keys()
	if len(codes) == 0 || !slices.IsSorted(codes) {
		return nil, fmt.Errorf("longlist.json keys are not sorted")
	}
	if !slices.Equal(codes, shortlist.Keys()) {
		return nil, fmt.Errorf("longlist.json and shortlist.json list different countries")
	}
	// A code becomes part of a path below, so it is two lowercase letters and nothing else.
	for _, code := range codes {
		if len(code) != 2 || code[0] < 'a' || code[0] > 'z' || code[1] < 'a' || code[1] > 'z' {
			return nil, fmt.Errorf("%q is not a two-letter lowercase code", code)
		}
	}

	// The core data and the assets: the upstream files byte for byte, each gzipped.
	currencies, shortlistCurrencies := map[string]bool{}, map[string]bool{}
	add("data/lists/longlist.json.gz", gzipFile(filepath.Join(res, "data", "longlist.json")))
	add("data/lists/shortlist.json.gz", gzipFile(filepath.Join(res, "data", "shortlist.json")))
	for _, code := range codes {
		country, err := readJSON(filepath.Join(res, "data", code+".json"))
		if err != nil {
			return nil, err
		}
		if alpha, _ := country.Get("iso_3166_1_alpha2"); alpha != strings.ToUpper(code) {
			return nil, fmt.Errorf("data/%s.json declares iso_3166_1_alpha2 %v", code, alpha)
		}
		if currency, ok := country.Get("currency"); ok {
			attr.Each(currency, func(key string, _ any) bool {
				currencies[key] = true
				return true
			})
		}
		entry, _ := shortlist.Get(code)
		if record, ok := entry.(*attr.Object); ok {
			// The shortlist names the primary currency by its code, or false when there is none.
			if primary, _ := record.Get("currency"); primary != nil {
				if code3, ok := primary.(string); ok {
					shortlistCurrencies[code3] = true
				}
			}
		}
		add("data/countries/"+code+".json.gz", gzipFile(filepath.Join(res, "data", code+".json")))
		add("data/translations/"+code+".json.gz", gzipFile(filepath.Join(res, "translations", code+".json")))
		add("flags/data/"+code+".svg.gz", gzipFile(filepath.Join(res, "flags", code+".svg")))
		add("geojson/data/"+code+".json.gz", gzipFile(filepath.Join(res, "geodata", code+".json")))
	}
	// CurrencyLoader::currencies() gets the same codes from both lists.
	if !slices.Equal(sortedKeys(currencies), sortedKeys(shortlistCurrencies)) {
		return nil, fmt.Errorf("the longlist currencies differ from the shortlist currencies")
	}
	entries, err := src.list(filepath.Join(res, "divisions"))
	if err != nil {
		return nil, err
	}
	for _, name := range entries {
		code := strings.TrimSuffix(name, ".json")
		if !slices.Contains(codes, code) {
			return nil, fmt.Errorf("divisions/%s is not a country in the data", name)
		}
		add("divisions/data/"+code+".json.gz", gzipFile(filepath.Join(res, "divisions", name)))
	}

	// The code tables.
	tables := &bytes.Buffer{}
	fmt.Fprintf(tables, header, fmt.Sprintf("%s %s (%s), commit %s,\n// resources/data/longlist.json and shortlist.json. Licence: MIT, Copyright (c) 2016-2021 Rinvex LLC;\n// the notice is kept in NOTICE at the module root. The data comes from countries/countries\n// (https://github.com/countries/countries), MIT, whose notice NOTICE keeps as well.",
		upstreamPackage, upstreamVersion, upstreamURL, upstreamCommit))
	fmt.Fprint(tables, "package codetable\n\n")
	fmt.Fprintf(tables, "// Countries lists the ISO 3166-1 alpha-2 codes of the %d countries in the data,\n// lowercase and sorted.\n", len(codes))
	fmt.Fprintln(tables, "var Countries = [...]string{")
	writeStrings(tables, codes)
	fmt.Fprintln(tables, "}")
	currencyCodes := sortedKeys(currencies)
	fmt.Fprintf(tables, "\n// Currencies lists the ISO 4217 codes of the %d currencies in the data,\n// uppercase and sorted.\n", len(currencyCodes))
	fmt.Fprintln(tables, "var Currencies = [...]string{")
	writeStrings(tables, currencyCodes)
	fmt.Fprintln(tables, "}")
	add("internal/codetable/codetable_gen.go", tables.Bytes())

	// The timezone and locale tables come from the PHP oracle's own ICU and tzdata.
	zones, err := zoneTable(fixtures, codes)
	if err != nil {
		return nil, err
	}
	add("zones_gen.go", zones)

	// Generated Go source is gofmt-formatted, so the module's formatting checks accept it.
	for i, out := range outputs {
		if strings.HasSuffix(out.path, ".go") {
			formatted, err := format.Source(out.data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", out.path, err)
			}
			outputs[i].data = formatted
		}
	}
	slices.SortFunc(outputs, func(a, b output) int { return strings.Compare(a.path, b.path) })
	return outputs, nil
}

const header = `// Code generated by internal/gen. DO NOT EDIT.
//
// Source: %s

`

// zoneTable writes the timezone and locale tables from the design vector in the shared fixtures:
// every time zone with its country, and the locales of every region ICU knows, of the PHP
// environment the fixtures were generated in. It checks what it derives against the getter sweep
// of the same fixtures, so a rule that disagrees with PHP's DateTimeZone::listIdentifiers or
// ResourceBundle::getLocales fails here instead of in the package's tests.
func zoneTable(fixtures string, codes []string) ([]byte, error) {
	vectorData, err := os.ReadFile(filepath.Join(fixtures, "timezones_locales.json"))
	if err != nil {
		return nil, fmt.Errorf("the shared fixtures hold no timezones_locales.json: %w", err)
	}
	var vector struct {
		AllZones        [][]string          `json:"all_zones"`
		LocalesByRegion map[string][]string `json:"locales_by_region"`
	}
	if err := json.Unmarshal(vectorData, &vector); err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, code := range codes {
		known[strings.ToUpper(code)] = true
	}
	timezones := map[string][]string{}
	zoneCount := 0
	for _, pair := range vector.AllZones {
		if len(pair) != 2 {
			return nil, fmt.Errorf("timezones_locales.json: a time zone entry is not [zone, country]: %v", pair)
		}
		// One zone, UTC, is filed under "??"; it belongs to no country.
		if known[pair[1]] {
			timezones[pair[1]] = append(timezones[pair[1]], pair[0])
			zoneCount++
		}
	}
	// ICU files its locales by region: a country's ISO alpha-2 code, or a UN M49 code such as 419.
	// PHP's getLocales() compares the attribute with every region ICU knows, so the table keeps
	// them all. Locales without a region are filed under "", which no attribute reaches.
	locales := vector.LocalesByRegion
	delete(locales, "")
	localeCount := 0
	for _, names := range locales {
		localeCount += len(names)
	}
	if err := checkZoneTables(fixtures, codes, timezones, locales); err != nil {
		return nil, err
	}

	manifestData, err := os.ReadFile(filepath.Join(fixtures, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var manifest struct {
		PHP      string `json:"php"`
		ICU      string `json:"icu"`
		TZData   string `json:"tzdata"`
		OSTZData string `json:"os_tzdata"`
	}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, err
	}
	tzdata := manifest.TZData
	if manifest.OSTZData != "" {
		tzdata += " (" + manifest.OSTZData + ")"
	}
	origin, _ := os.ReadFile(filepath.Join(fixtures, "SOURCE"))
	source := fmt.Sprintf("the design vector in the shared PHP fixtures (testdata/conformance/timezones_locales.json):\n"+
		"// every time zone with its country, and the locales of every region ICU knows, as %s %s listed them on\n"+
		"// PHP %s with ICU %s and tzdata %s. The tables match the fixtures' own getter sweep for all %d countries.\n"+
		"// ICU data: Copyright (c) 1991-2022 Unicode, Inc.; the licence is LICENSES/Unicode-ICU.txt at the module root.\n"+
		"// Time zone data: public domain (https://www.iana.org/time-zones).\n//\n%s",
		upstreamPackage, upstreamVersion, manifest.PHP, manifest.ICU, tzdata, len(codes), commentLines(string(origin)))
	out := &bytes.Buffer{}
	fmt.Fprintf(out, header, source)
	fmt.Fprint(out, "package countries\n\n")
	fmt.Fprintln(out, "// countryTimezones maps the ISO 3166-1 alpha-2 code, as the data stores it, to the IANA time zone names")
	fmt.Fprintln(out, "// of the country, in the order PHP's DateTimeZone::listIdentifiers returns them.")
	fmt.Fprintln(out, "var countryTimezones = map[string][]string{")
	if written := writeZones(out, timezones, codes); written != zoneCount {
		return nil, fmt.Errorf("wrote %d time zones, kept %d", written, zoneCount)
	}
	fmt.Fprintln(out, "}")
	fmt.Fprintln(out, "\n// regionLocales maps a region code, as ICU spells it, to the ICU locales of the region, in the order")
	fmt.Fprintln(out, "// PHP's ResourceBundle::getLocales returns them. A country's region is its ISO 3166-1 alpha-2 code, as")
	fmt.Fprintln(out, "// the data stores it; 001, 150 and 419 are UN M49 region codes.")
	fmt.Fprintln(out, "var regionLocales = map[string][]string{")
	if written := writeTable(out, locales); written != localeCount {
		return nil, fmt.Errorf("wrote %d locales, kept %d", written, localeCount)
	}
	fmt.Fprintln(out, "}")
	return out.Bytes(), nil
}

// checkZoneTables compares the derived tables with getTimezones() and getLocales() as the fixture
// sweep recorded them for every country.
func checkZoneTables(fixtures string, codes []string, timezones, locales map[string][]string) error {
	file, err := os.Open(filepath.Join(fixtures, "getters_country.jsonl"))
	if err != nil {
		return err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<24)
	seen := map[string]bool{}
	for scanner.Scan() {
		var row struct {
			Code    string `json:"code"`
			Getters struct {
				Timezones result `json:"getTimezones"`
				Locales   result `json:"getLocales"`
			} `json:"getters"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return err
		}
		if !row.Getters.Timezones.OK || !row.Getters.Locales.OK {
			return fmt.Errorf("the sweep records an error for %s's time zones or locales", row.Code)
		}
		seen[row.Code] = true
		if got, want := timezones[strings.ToUpper(row.Code)], row.Getters.Timezones.Value; !slices.Equal(got, want) {
			return fmt.Errorf("time zones of %s: derived %v, sweep %v", row.Code, got, want)
		}
		if got, want := locales[strings.ToUpper(row.Code)], row.Getters.Locales.Value; !slices.Equal(got, want) {
			return fmt.Errorf("locales of %s: derived %v, sweep %v", row.Code, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(seen) != len(codes) {
		return fmt.Errorf("the sweep covers %d countries, the data has %d", len(seen), len(codes))
	}
	return nil
}

// commentLines turns every non-empty line of text into a // comment line.
func commentLines(text string) string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, "// "+line)
		}
	}
	return strings.Join(lines, "\n")
}

// result is one getter's outcome in the sweep.
type result struct {
	OK    bool     `json:"ok"`
	Value []string `json:"value"`
}

// writeZones writes the entry of every country, keyed by its uppercase code, and returns how many
// names it wrote.
func writeZones(out *bytes.Buffer, table map[string][]string, codes []string) int {
	written := 0
	for _, code := range codes {
		names := table[strings.ToUpper(code)]
		written += len(names)
		writeEntry(out, strings.ToUpper(code), names)
	}
	return written
}

// writeTable writes every entry of a table in key order, and returns how many names it wrote.
func writeTable(out *bytes.Buffer, table map[string][]string) int {
	written := 0
	for _, key := range slices.Sorted(maps.Keys(table)) {
		names := table[key]
		written += len(names)
		writeEntry(out, key, names)
	}
	return written
}

// writeEntry writes one entry of a table.
func writeEntry(out *bytes.Buffer, key string, names []string) {
	fmt.Fprintf(out, "\t%q: ", key)
	if len(names) == 0 {
		fmt.Fprintln(out, "{},")
		return
	}
	fmt.Fprintln(out, "[]string{")
	writeStrings(out, names)
	fmt.Fprintln(out, "},")
}

func writeStrings(out *bytes.Buffer, values []string) {
	for _, value := range values {
		fmt.Fprintf(out, "\t%q,\n", value)
	}
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func readJSON(path string) (*attr.Object, error) {
	data, err := src.readFile(path)
	if err != nil {
		return nil, err
	}
	obj, err := attr.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return obj, nil
}

// gzipFile returns the file's bytes gzipped with an empty header, so the output depends on the
// content only.
func gzipFile(path string) []byte {
	data, err := src.readFile(path)
	if err != nil {
		panic(err)
	}
	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		panic(err)
	}
	if _, err := writer.Write(data); err != nil {
		panic(err)
	}
	if err := writer.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func writeOutputs(root string, outputs []output) error {
	wanted := map[string]bool{}
	for _, out := range outputs {
		wanted[out.path] = true
	}
	for _, dir := range managedDirs {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			path := filepath.ToSlash(filepath.Join(dir, entry.Name()))
			if entry.IsDir() || wanted[path] {
				continue
			}
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				return err
			}
			fmt.Println("removed " + path)
		}
	}
	for _, out := range outputs {
		path := filepath.Join(root, out.path)
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, out.data) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, out.data, 0o644); err != nil {
			return err
		}
		fmt.Println("wrote " + out.path)
	}
	return nil
}

func checkOutputs(root string, outputs []output) error {
	wanted := map[string]bool{}
	for _, out := range outputs {
		wanted[out.path] = true
	}
	var problems []string
	for _, out := range outputs {
		old, err := os.ReadFile(filepath.Join(root, out.path))
		switch {
		case err != nil:
			problems = append(problems, "missing "+out.path)
		case !bytes.Equal(old, out.data):
			problems = append(problems, "changed "+out.path)
		}
	}
	for _, dir := range managedDirs {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			problems = append(problems, "unreadable "+dir)
			continue
		}
		for _, entry := range entries {
			path := filepath.ToSlash(filepath.Join(dir, entry.Name()))
			if !entry.IsDir() && !wanted[path] {
				problems = append(problems, "stale "+path)
			}
		}
	}
	if len(problems) == 0 {
		fmt.Println("generated files are current")
		return nil
	}
	return fmt.Errorf("generated files are not current; run go run ./internal/gen:\n%s", strings.Join(problems, "\n"))
}
