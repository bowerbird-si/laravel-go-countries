package countries_test

import (
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/bowerbird-si/laravel-go-countries"

// The countries package and its three data packages use the standard library and this module
// alone, so importing them pulls no third-party module into a program.
func TestPackagesKeepTheirDependencies(t *testing.T) {
	for _, pkg := range []string{".", "flags", "geojson", "divisions"} {
		for _, dep := range goList(t, "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "./"+pkg) {
			if !ownPackage(dep) {
				t.Errorf("the %s package depends on %s", pkg, dep)
			}
		}
	}
}

// Only the Laravel rule package depends on the framework. What the framework itself needs is not
// this module's choice, so the test looks at the rule package's own imports.
func TestTheRulePackageImportsOnlyTheFramework(t *testing.T) {
	for _, dep := range goList(t, "-f", `{{join .Imports "\n"}}`, "./countryrule") {
		standard := !strings.Contains(strings.SplitN(dep, "/", 2)[0], ".")
		framework := dep == "go.laravel.com" || strings.HasPrefix(dep, "go.laravel.com/")
		if !standard && !framework && !ownPackage(dep) {
			t.Errorf("the countryrule package imports %s", dep)
		}
	}
}

func ownPackage(path string) bool {
	return path == module || strings.HasPrefix(path, module+"/")
}

func goList(t *testing.T, args ...string) []string {
	t.Helper()
	out, err := exec.Command("go", append([]string{"list"}, args...)...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			t.Fatalf("go list %s: %v\n%s", strings.Join(args, " "), err, exit.Stderr)
		}
		t.Fatalf("go list %s: %v", strings.Join(args, " "), err)
	}
	return strings.Fields(string(out))
}
