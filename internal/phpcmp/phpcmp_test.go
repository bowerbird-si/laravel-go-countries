package phpcmp

import (
	"errors"
	"testing"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// The expectations were read off PHP 8.5 before they were written down; the shared fixtures in the
// root package hold PHP's own comparison matrix.
func TestMatchFollowsPHP8(t *testing.T) {
	object := func(pairs ...any) *attr.Object {
		o := attr.New()
		for i := 0; i < len(pairs); i += 2 {
			o.Set(pairs[i].(string), pairs[i+1])
		}
		return o
	}
	incomparableA := object("k", int64(1))
	incomparableB := object("AF", "Africa")
	cases := []struct {
		a, b any
		op   string
		want bool
	}{
		// null
		{nil, nil, "==", true}, {nil, false, "==", true}, {nil, true, "==", false},
		{nil, "", "==", true}, {nil, "0", "==", false}, {nil, "abc", "==", false},
		{nil, int64(0), "==", true}, {nil, int64(1), "==", false}, {nil, int64(-1), "==", false},
		{nil, []any{}, "==", true}, {nil, []any{int64(0)}, "==", false},
		{nil, "0", "<", true}, {nil, "", "<", false}, {nil, int64(0), "<", false}, {nil, int64(1), "<", true},
		// false and true against strings and numbers
		{false, "0", "==", true}, {false, "", "==", true}, {false, "abc", "==", false}, {false, "1", "==", false},
		{false, "0", "<", false}, {false, int64(0), "==", true}, {false, int64(1), "==", false},
		{true, "abc", "==", true}, {true, "", "==", false}, {true, "0", "==", false},
		{true, int64(1), "==", true}, {true, int64(0), "==", false}, {true, "", ">", true},
		// numbers against strings
		{int64(0), "", "==", false}, {int64(0), "0", "==", true}, {int64(0), "abc", "==", false}, {int64(0), "abc", "<", true},
		{int64(0), "", ">", true}, {int64(0), "0x1A", "<", true}, {int64(1), "0x1A", ">", true},
		{int64(1), "1", "==", true}, {int64(1), "1.0", "==", true}, {int64(1), " 1", "==", true}, {int64(1), "1 ", "==", true},
		{int64(1), "01", "==", true}, {int64(1), "1e2", "==", false}, {int64(100), "1e2", "==", true}, {int64(26), "0x1A", "==", false},
		{int64(818), 818.0, "==", true}, {int64(818), 818.0, "===", false},
		{818.0, "818", "===", false}, {818.0, "818.0", "==", true},
		// A float against a text compares as text, after PHP's (string) conversion of the float, which
		// writes a one-digit exponent without a leading zero.
		{1e-5, "1.0E-1x", ">", true}, {1e-5, "1.0E-1x", "<", false}, {1e21, "1.0E+21x", "<", true},
		{1e21, "1.0E+21x", "==", false}, {1e21, "1.0E+2x", "<", true}, {1e-5, "1.0E-05", "==", true},
		{1e-5, "1.0E-05", "<", false},
		// strings against strings
		{"1", "01", "==", true}, {"1", "1.0", "==", true}, {"abc", "0", "==", false}, {"10", "9", "==", false},
		{"10", "9", "<", false}, {"10", "9", ">", true}, {"abc", "abd", "<", true}, {"", "abc", "<", true},
		// arrays against scalars
		{[]any{}, false, "==", true}, {[]any{int64(0)}, false, "==", false}, {[]any{}, int64(0), "==", false},
		{[]any{int64(0)}, "0", "==", false}, {"a", []any{}, "<", true}, {[]any{}, "a", ">", true},
		{[]any{}, int64(100), ">", true}, {[]any{}, int64(100), "<", false}, {true, []any{int64(0)}, "==", true},
		{true, []any{}, "==", false}, {[]any{int64(0)}, false, ">", true}, {[]any{int64(0)}, true, "<", false},
		// arrays against arrays
		{[]any{int64(0)}, []any{"0"}, "==", true}, {[]any{int64(1), int64(2)}, []any{int64(2), int64(1)}, "==", false},
		{[]any{int64(1), int64(2)}, []any{int64(1), int64(2)}, "===", true}, {[]any{int64(1)}, []any{1.0}, "===", false},
		{object("a", int64(1), "b", int64(2)), object("b", int64(2), "a", int64(1)), "===", false},
		{object("a", int64(1), "b", int64(2)), object("b", int64(2), "a", int64(1)), "==", true},
		{[]any{int64(1), int64(2)}, []any{int64(2), int64(1)}, "<", true}, {[]any{int64(2), int64(1)}, []any{int64(1), int64(2)}, ">", true},
		{[]any{}, []any{int64(1)}, "<", true}, {[]any{int64(1)}, []any{}, ">=", true},
		{[]any{int64(1)}, []any{int64(1), int64(2)}, "<", true},
		// incomparable arrays: neither less nor greater, in both operand orders
		{incomparableA, incomparableB, "==", false}, {incomparableA, incomparableB, "<", false}, {incomparableA, incomparableB, ">", false},
		{incomparableB, incomparableA, "<", false}, {incomparableB, incomparableA, ">", false},
		{incomparableA, incomparableB, "<=", false}, {incomparableA, incomparableB, ">=", false}, {incomparableA, incomparableB, "!=", true},
		// the other spellings of the operators
		{int64(1), "1", "=", true}, {int64(1), "1", "===", false}, {int64(1), "2", "<>", true}, {int64(1), "2", "!=", true},
		{int64(1), "1", "!==", true}, {"1", "1", "!==", false}, {int64(2), int64(1), ">=", true}, {int64(1), int64(2), "<=", true},
		{int64(2), int64(1), "<=", false},
	}
	for _, c := range cases {
		got, err := Match(c.a, c.b, c.op)
		if err != nil || got != c.want {
			t.Errorf("Match(%#v, %#v, %q) = %v, %v; PHP: %v", c.a, c.b, c.op, got, err, c.want)
		}
	}
	if _, err := Match(nil, nil, "LIKE"); !errors.Is(err, ErrInvalidOperator) {
		t.Errorf("an unknown operator gave %v, want ErrInvalidOperator", err)
	}
}

func TestNumericString(t *testing.T) {
	cases := map[string]any{
		"1": int64(1), " 1": int64(1), "1 ": int64(1), "+1": int64(1), "-1": int64(-1), "-0": int64(0), "01": int64(1),
		"1.0": 1.0, "1e2": 100.0, "5.": 5.0, ".5": 0.5, "\t1": int64(1),
		"9223372036854775808": 9223372036854775808.0,
		"":                    nil, "0x1A": nil, "NAN": nil, "1e": nil, ".": nil, "1_0": nil, "1 2": nil, "--1": nil,
	}
	for s, want := range cases {
		got, ok := NumericString(s)
		if !ok != (want == nil) || want != nil && got != want {
			t.Errorf("NumericString(%q) = %#v, %v; PHP: %#v", s, got, ok, want)
		}
	}
}

// A value prepared for many records, and the elements of an array prepared on first use, answer as
// a value compared once does, for every operator, on numeric and other texts, numbers, null, bools,
// lists and maps. The answers themselves are PHP's, in TestConformanceComparison.
func TestPreparedAgreesWithMatch(t *testing.T) {
	object := attr.New()
	object.Set("b", "2")
	object.Set("a", []any{"1", nil})
	values := []any{
		"1000", "1e3", "abc", "", "9223372036854775808", " 1 ", int64(1), 1.5, nil, false,
		[]any{int64(1)}, []any{"1000", nil, "1e3"}, []any{"abc", true, int64(3)}, object,
	}
	operators := []string{"=", "==", "!=", "<>", "<", ">", "<=", ">=", "===", "!=="}
	for _, a := range values {
		for _, b := range values {
			prepared := Prepare(b)
			for _, operator := range operators {
				want, _ := Match(a, b, operator)
				got, err := prepared.Match(a, operator)
				if err != nil || got != want {
					t.Errorf("Prepare(%#v).Match(%#v, %s) = %v, %v; Match says %v", b, a, operator, got, err, want)
				}
				// The same operand on the other side, as the operators > and >= place it.
				if less, _ := Match(b, a, "<"); (prepared.CompareSwapped(a) < 0) != less {
					t.Errorf("Prepare(%#v).CompareSwapped(%#v) orders differently from Match", b, a)
				}
			}
		}
	}
	unknown := Prepare("x")
	if _, err := unknown.Match(nil, "LIKE"); !errors.Is(err, ErrInvalidOperator) {
		t.Errorf("an unknown operator gave %v, want ErrInvalidOperator", err)
	}
}

func TestNumberString(t *testing.T) {
	for _, c := range []struct {
		n    any
		want string
	}{{int64(818), "818"}, {2.02, "2.02"}, {0.1 + 0.2, "0.3"}, {1e20, "1.0E+20"}, {31.0, "31"},
		{1e-5, "1.0E-5"}, {-1e-5, "-1.0E-5"}, {1.5e-7, "1.5E-7"}, {1e-10, "1.0E-10"}, {0.0001, "0.0001"},
		{1e13, "10000000000000"}, {1e14, "1.0E+14"}, {1e21, "1.0E+21"}, {1e100, "1.0E+100"},
		{123456789012345678.0, "1.2345678901235E+17"}} {
		if got := NumberString(c.n); got != c.want {
			t.Errorf("NumberString(%v) = %q, PHP: %q", c.n, got, c.want)
		}
	}
}
