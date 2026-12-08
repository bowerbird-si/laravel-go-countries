package countries

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestLookupCurrencyMissDoesNotLoadTable(t *testing.T) {
	// Run only this test in a fresh process, independent of which tests loaded the table.
	const child = "COUNTRIES_TEST_COLD_CURRENCY"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLookupCurrencyMissDoesNotLoadTable$")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cold lookup: %v\n%s", err, out)
		}
		return
	}
	if currencyList != nil {
		t.Fatal("currency table was already loaded")
	}
	for _, code := range []string{"?", "ZZZ"} {
		if got, err := LookupCurrency(code); !got.IsZero() || !errors.Is(err, ErrInvalidCurrency) {
			t.Fatalf("LookupCurrency(%q) = %v, %v; want zero value and ErrInvalidCurrency", code, got, err)
		}
		if currencyList != nil {
			t.Fatalf("LookupCurrency(%q) loaded the table on a miss", code)
		}
	}
	// The cold fast path must not reject a code that PHP's case conversion expands.
	if got, err := LookupCurrency("ßp"); err != nil || got.Code() != "SSP" {
		t.Fatalf("LookupCurrency(ßp) = %v, %v; want SSP", got, err)
	}
}
