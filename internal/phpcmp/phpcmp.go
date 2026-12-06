// Package phpcmp compares the values of an attribute tree the way PHP 8's comparison operators do.
// CountryLoader::where() passes them to ==, ===, <, >, <=, >= and !=, so the port needs PHP's
// conversions: null against "" and "0", numeric strings, bools against arrays.
package phpcmp

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// ErrInvalidOperator is returned by Match for an operator PHP does not define. CountryLoader::where
// silently uses = for one; the port reports it.
var ErrInvalidOperator = errors.New("phpcmp: invalid comparison operator")

// unordered is the result for a NaN against anything, and for an array that lacks a key of the
// array it is compared with. PHP's <, >, <=, >= and == are then all false; the value compares false
// against -1, 0 and 1, so an operator that tests the sign sees "false".
const unordered = 2

// Match reports whether `retrieved operator value` holds, for the operators CountryLoader::where
// accepts: = == != <> < > <= >= === !==. As PHP compiles them, a > b is b < a, so two arrays that
// are incomparable are neither less nor greater whatever the operand order.
func Match(retrieved, value any, operator string) (bool, error) {
	switch operator {
	case "=", "==":
		return Compare(retrieved, value) == 0, nil
	case "!=", "<>":
		return Compare(retrieved, value) != 0, nil
	case "===":
		return Identical(retrieved, value), nil
	case "!==":
		return !Identical(retrieved, value), nil
	case "<":
		return Compare(retrieved, value) < 0, nil
	case "<=":
		c := Compare(retrieved, value)
		return c < 0 || c == 0, nil
	case ">":
		return Compare(value, retrieved) < 0, nil
	case ">=":
		c := Compare(value, retrieved)
		return c < 0 || c == 0, nil
	}
	return false, fmt.Errorf("%w: %q", ErrInvalidOperator, operator)
}

// Compare returns -1, 0 or 1 as PHP's < and <= see a and b, and unordered for a NaN. Two arrays
// of the same size with different keys give 1: PHP calls them incomparable, and because it swaps
// the operands of >, they are neither less nor greater.
func Compare(a, b any) int {
	aArray, bArray := attr.IsArray(a), attr.IsArray(b)
	if aArray && bArray {
		return compareArrays(a, b)
	}
	if aArray || bArray {
		if !aArray {
			return -Compare(b, a)
		}
		switch b.(type) {
		case nil, bool: // PHP compares an array with null or a bool as two bools.
			return compareBools(a, b)
		}
		return 1 // PHP: an array is greater than every string and number.
	}
	ka, kb := kind(a), kind(b)
	if isBoolish(ka) && isBoolish(kb) {
		return compareBools(a, b)
	}
	if isBoolish(ka) {
		if ka == kindNull && kb == kindString {
			// PHP: null against a string compares as "" against the string.
			if b.(string) == "" {
				return 0
			}
			return -1
		}
		return compareBools(a, b) // PHP: null against a number, and a bool against anything, compare as two bools.
	}
	if isBoolish(kb) {
		return -Compare(b, a)
	}
	if ka == kindNumber && kb == kindNumber {
		return compareNumbers(a, b)
	}
	if ka == kindNumber {
		return compareNumberString(a, b.(string))
	}
	if kb == kindNumber {
		return -compareNumberString(b, a.(string))
	}
	return compareStrings(a.(string), b.(string))
}

// Equal reports PHP's a == b.
func Equal(a, b any) bool { return Compare(a, b) == 0 }

// Identical reports PHP's a === b: the same types, arrays with the same keys in the same order.
func Identical(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !Identical(x[i], y[i]) {
				return false
			}
		}
		return true
	case *attr.Object:
		y, ok := b.(*attr.Object)
		if !ok || x.Len() != y.Len() {
			return false
		}
		for i := range x.Len() {
			ka, va := x.At(i)
			kb, vb := y.At(i)
			if ka != kb || !Identical(va, vb) {
				return false
			}
		}
		return true
	}
	return a == b
}

const (
	kindNull = iota
	kindBool
	kindNumber
	kindString
)

func kind(v any) int {
	switch v.(type) {
	case nil:
		return kindNull
	case bool:
		return kindBool
	case int64, float64:
		return kindNumber
	}
	return kindString
}

func isBoolish(k int) bool { return k == kindNull || k == kindBool }

func compareBools(a, b any) int {
	x, y := Truthy(a), Truthy(b)
	switch {
	case x == y:
		return 0
	case x:
		return 1
	}
	return -1
}

// Truthy reports PHP's boolean value of v: null and false, 0, "" and "0", and an empty array are
// false; everything else, NaN included, is true.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0"
	case int64:
		return x != 0
	case float64:
		return x != 0
	}
	return attr.Count(v) > 0
}

// compareArrays is PHP's zend_compare_arrays: fewer elements means smaller; otherwise every key of a
// must be in b and the first pair of values that differs decides.
func compareArrays(a, b any) int {
	if ca, cb := attr.Count(a), attr.Count(b); ca != cb {
		if ca > cb {
			return 1
		}
		return -1
	}
	result := 0
	attr.Each(a, func(key string, va any) bool {
		vb, ok := attr.Has(b, key)
		if !ok {
			result = 1 // incomparable
			return false
		}
		if c := Compare(va, vb); c != 0 {
			result = c
			return false
		}
		return true
	})
	return result
}

func compareNumbers(a, b any) int {
	x, aInt := a.(int64)
	y, bInt := b.(int64)
	if aInt && bInt {
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	fx, _ := attr.Float(a)
	fy, _ := attr.Float(b)
	switch {
	case math.IsNaN(fx) || math.IsNaN(fy):
		return unordered
	case fx < fy:
		return -1
	case fx > fy:
		return 1
	}
	return 0
}

func compareNumberString(n any, s string) int {
	if num, ok := NumericString(s); ok {
		return compareNumbers(n, num)
	}
	return strings.Compare(NumberString(n), s)
}

func compareStrings(a, b string) int {
	na, aNum := NumericString(a)
	nb, bNum := NumericString(b)
	if aNum && bNum {
		return compareNumbers(na, nb)
	}
	return strings.Compare(a, b)
}

// NumericString parses s as PHP's is_numeric does: optional surrounding whitespace, an optional
// sign, digits with an optional fraction and an optional exponent. An integer without a fraction
// or exponent is an int64 when it fits, and everything else a float64.
func NumericString(s string) (any, bool) {
	s = strings.Trim(s, " \t\n\r\v\f")
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for isDigit(s, i) {
		i++
		digits++
	}
	fraction := false
	if i < len(s) && s[i] == '.' {
		fraction = true
		i++
		for isDigit(s, i) {
			i++
			digits++
		}
	}
	if digits == 0 {
		return nil, false
	}
	exponent := false
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		exponent = true
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exponentDigits := 0
		for isDigit(s, i) {
			i++
			exponentDigits++
		}
		if exponentDigits == 0 {
			return nil, false
		}
	}
	if i != len(s) {
		return nil, false
	}
	if !fraction && !exponent {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n, true
		}
		// Past PHP_INT_MAX the number is a float, as in PHP.
	}
	f, err := strconv.ParseFloat(s, 64)
	if errors.Is(err, strconv.ErrRange) {
		return f, true // PHP has no range error for a numeric string: "1e400" is worth INF
	}
	if err != nil {
		return nil, false
	}
	return f, true
}

func isDigit(s string, i int) bool { return i < len(s) && s[i] >= '0' && s[i] <= '9' }

// NumberString is PHP's (string) conversion of a number: an integer in decimal, a float with the
// default precision of 14 significant digits.
func NumberString(n any) string {
	switch x := n.(type) {
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		switch {
		case math.IsNaN(x):
			return "NAN"
		case math.IsInf(x, 1):
			return "INF"
		case math.IsInf(x, -1):
			return "-INF"
		}
		s := strconv.FormatFloat(x, 'G', 14, 64)
		// PHP writes an exponent as 1.0E+25; Go drops the ".0".
		if i := strings.IndexByte(s, 'E'); i > 0 && !strings.Contains(s[:i], ".") {
			s = s[:i] + ".0" + s[i:]
		}
		return s
	}
	return ""
}
