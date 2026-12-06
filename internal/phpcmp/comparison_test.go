package phpcmp

import (
	"errors"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/fixtures"
)

// The shared fixtures hold what PHP's operatorForWhere() answers for every pair of a value matrix
// and every operator. Each pair is a case; a failure names it.
func TestConformanceComparison(t *testing.T) {
	const dir = "../../testdata/conformance"
	for _, line := range fixtures.Lines(t, dir, "comparison.jsonl") {
		row := fixtures.Object(t, fixtures.Tree(t, line))
		id, _ := fixtures.Get(row, "id").(string)
		a, b := fixtures.Get(row, "a"), fixtures.Get(row, "b")
		results := fixtures.Object(t, fixtures.Get(row, "results"))
		t.Run(id, func(t *testing.T) {
			attr.Each(results, func(operator string, want any) bool {
				got, err := Match(a, b, operator)
				switch {
				case operator == "unknown":
					// PHP answers with = for an operator it does not know; the port reports it.
					if !errors.Is(err, ErrInvalidOperator) {
						t.Errorf("%s %s %s: an unknown operator gave %v, want ErrInvalidOperator", operator, fixtures.Show(a), fixtures.Show(b), err)
					}
				case err != nil:
					t.Errorf("%s %s %s: %v", operator, fixtures.Show(a), fixtures.Show(b), err)
				case got != (want == true):
					t.Errorf("%s %s %s: Go says %v, PHP %v", operator, fixtures.Show(a), fixtures.Show(b), got, want)
				}
				return true
			})
		})
	}
}
