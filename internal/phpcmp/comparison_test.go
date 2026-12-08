package phpcmp

import (
	"errors"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

// The shared fixtures hold what PHP's operatorForWhere() answers for every pair of a value matrix
// and every operator. Each pair is a case, for a value compared once and for one prepared for many
// records, as Where prepares it; a failure names it.
func TestConformanceComparison(t *testing.T) {
	const dir = "../../testdata/conformance"
	for _, line := range fixtures.Lines(t, dir, "comparison.jsonl") {
		row := fixtures.Object(t, fixtures.Tree(t, line))
		id, _ := fixtures.Get(row, "id").(string)
		a, b := fixtures.Get(row, "a"), fixtures.Get(row, "b")
		results := fixtures.Object(t, fixtures.Get(row, "results"))
		t.Run(id, func(t *testing.T) {
			prepared := Prepare(b)
			attr.Each(results, func(operator string, want any) bool {
				got, err := Match(a, b, operator)
				preparedGot, preparedErr := prepared.Match(a, operator)
				for _, path := range []struct {
					name string
					got  bool
					err  error
				}{{"Match", got, err}, {"a prepared value", preparedGot, preparedErr}} {
					switch {
					case operator == "unknown":
						// PHP answers with = for an operator it does not know; the port reports it.
						if !errors.Is(path.err, ErrInvalidOperator) {
							t.Errorf("%s through %s, %s %s: an unknown operator gave %v, want ErrInvalidOperator", operator, path.name, fixtures.Show(a), fixtures.Show(b), path.err)
						}
					case path.err != nil:
						t.Errorf("%s through %s, %s %s: %v", operator, path.name, fixtures.Show(a), fixtures.Show(b), path.err)
					case path.got != (want == true):
						t.Errorf("%s through %s, %s %s: Go says %v, PHP %v", operator, path.name, fixtures.Show(a), fixtures.Show(b), path.got, want)
					}
				}
				return true
			})
		})
	}
}
