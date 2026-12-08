package countries_test

import (
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries"
)

func BenchmarkWhereNumericText(b *testing.B) {
	benchmarkWhere(b, "capital", strings.Repeat("9", 4096))
}

func BenchmarkWhereThreeWildcards(b *testing.B) {
	benchmarkWhere(b, "*.*.*", "not a match")
}

func benchmarkWhere(b *testing.B, path, value string) {
	b.Helper()
	if _, err := countries.Where(path, "=", value); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := countries.Where(path, "=", value); err != nil {
			b.Fatal(err)
		}
	}
}
