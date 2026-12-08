package countries_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The countries package and its three data packages use the standard library and this module
// alone, so importing them pulls no third-party module into a program. Only the Laravel rule
// package depends on the framework.
func TestPackagesKeepTheirDependencies(t *testing.T) {
	const module = "github.com/bowerbird-si/laravel-go-countries"
	for _, pkg := range []string{".", "flags", "geojson", "divisions", "countryrule"} {
		cmd := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "./"+pkg)
		out, err := cmd.Output()
		if err != nil {
			if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
				t.Fatalf("go list %s: %v\n%s", pkg, err, exit.Stderr)
			}
			t.Fatalf("go list %s: %v", pkg, err)
		}
		for _, dep := range strings.Fields(string(out)) {
			own := dep == module || strings.HasPrefix(dep, module+"/")
			framework := dep == "go.laravel.com" || strings.HasPrefix(dep, "go.laravel.com/")
			if !own && !(framework && pkg == "countryrule") {
				t.Errorf("the %s package depends on %s", pkg, dep)
			}
		}
	}
}
