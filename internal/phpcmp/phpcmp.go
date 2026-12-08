// Package phpcmp compares the values of an attribute tree the way PHP 8's comparison operators do.
// CountryLoader::where() passes them to ==, ===, <, >, <=, >= and !=, so the port needs PHP's
// conversions: null against "" and "0", numeric strings, bools against arrays.
package phpcmp

import (
	"cmp"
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
	x, aNum := parseNumber(a)
	y, bNum := parseNumber(b)
	if !aNum || !bNum {
		return strings.Compare(a, b)
	}
	return smartCompare(a, x, b, y)
}

// smartCompare is PHP's zendi_smart_strcmp(), the order of two numeric strings. The strings are
// passed along because PHP falls back to comparing them for integers a double cannot tell apart.
func smartCompare(a string, x number, b string, y number) int {
	// Two integers that overflowed to the same side lost the digits that differ.
	if x.oflow != 0 && x.oflow == y.oflow && x.f-y.f == 0 {
		return strings.Compare(a, b)
	}
	if !x.isInt || !y.isInt {
		switch {
		case x.isInt:
			if y.oflow != 0 {
				return -y.oflow // PHP: an integer past LONG_MAX or LONG_MIN lies beyond every long.
			}
			x.f = float64(x.i)
		case y.isInt:
			if x.oflow != 0 {
				return x.oflow
			}
			y.f = float64(y.i)
		case x.f == y.f && !finite(x.f):
			return strings.Compare(a, b) // PHP: two infinities of one sign compare as strings.
		}
		switch d := x.f - y.f; {
		case d > 0:
			return 1
		case d < 0:
			return -1
		}
		return 0
	}
	return cmp.Compare(x.i, y.i)
}

// NumericString parses s as PHP's is_numeric does: optional surrounding whitespace, an optional
// sign, digits with an optional fraction and an optional exponent. An integer without a fraction
// or exponent is an int64 when it fits, and everything else a float64.
func NumericString(s string) (any, bool) {
	n, ok := parseNumber(s)
	if !ok {
		return nil, false
	}
	if n.isInt {
		return n.i, true
	}
	return n.f, true
}

// number is a numeric string as PHP's _is_numeric_string_ex() reads it.
type number struct {
	isInt bool
	i     int64
	f     float64
	oflow int // -1 or 1 when the integer before a fraction or exponent does not fit a long
}

const longMinDigits = "9223372036854775808"

// parseNumber follows _is_numeric_string_ex() step by step, because where() inherits its quirks:
// PHP marks the overflow after twenty integer digits, before it reads a fraction or exponent, and
// its check of a nineteen-digit integer compares the rest of the string too, so LONG_MIN followed
// by whitespace counts as an overflow.
func parseNumber(s string) (number, bool) {
	str := s
	for len(str) > 0 && isSpace(str[0]) {
		str = str[1:]
	}
	i := 0
	neg := false
	if i < len(str) && (str[i] == '-' || str[i] == '+') {
		neg = str[i] == '-'
		i++
	}
	if i >= len(str) || !isDigit(str[i]) {
		if i+1 >= len(str) || str[i] != '.' || !isDigit(str[i+1]) {
			return number{}, false
		}
		return parseDouble(str, neg, false)
	}
	for i < len(str) && str[i] == '0' {
		i++
	}
	start, end := i, i
	for end-start < 20 && end < len(str) && isDigit(str[end]) {
		end++
	}
	if end-start == 20 || continuesAsDouble(str, end) {
		return parseDouble(str, neg, end-start == 20)
	}
	// An integer: only whitespace may follow it.
	for i := end; i < len(str); i++ {
		if !isSpace(str[i]) {
			return number{}, false
		}
	}
	if end-start == 19 {
		// PHP compares the digits and the rest of the string, so whitespace after LONG_MIN reads
		// as a number past it.
		cmpDigits := strings.Compare(str[start:], longMinDigits)
		if !(cmpDigits < 0 || (cmpDigits == 0 && neg)) {
			return parseDouble(str, neg, true)
		}
	}
	u, _ := strconv.ParseUint(str[start:end], 10, 64)
	n := number{isInt: true, i: int64(u)}
	if neg {
		n.i = -int64(u) // LONG_MIN is 9223372036854775808 negated, as in PHP.
	}
	return n, true
}

// continuesAsDouble reports whether a point, or an exponent with digits, follows the integer
// digits at s[i:], which makes the value a double.
func continuesAsDouble(s string, i int) bool {
	return i < len(s) && (s[i] == '.' || exponentWithDigits(s, i))
}

// exponentWithDigits reports whether an exponent with digits starts at s[i].
func exponentWithDigits(s string, i int) bool {
	if s[i] != 'e' && s[i] != 'E' {
		return false
	}
	if i+1 < len(s) && (s[i+1] == '-' || s[i+1] == '+') {
		i++
	}
	return i+1 < len(s) && isDigit(s[i+1])
}

// parseDouble reads the double that PHP's zend_strtod() makes of str, and reports false when
// anything but whitespace follows it. oflow says the integer before the point or exponent did not
// fit a long.
func parseDouble(str string, neg, oflow bool) (number, bool) {
	f, end := strtod(str)
	for end < len(str) && isSpace(str[end]) {
		end++
	}
	if end != len(str) {
		return number{}, false
	}
	n := number{f: f}
	if oflow {
		n.oflow = 1
		if neg {
			n.oflow = -1
		}
	}
	return n, true
}

// strtod is C's strtod() for the numbers PHP's grammar allows: the value, and the length of the
// prefix it read. The grammar is a subset of Go's, so the only error is the range error, which PHP
// does not have: "1e400" is INF.
func strtod(s string) (float64, int) {
	i := 0
	if i < len(s) && (s[i] == '-' || s[i] == '+') {
		i++
	}
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && isDigit(s[i]) {
			i++
		}
	}
	if i < len(s) && exponentWithDigits(s, i) {
		i++
		if i < len(s) && (s[i] == '-' || s[i] == '+') {
			i++
		}
		for i < len(s) && isDigit(s[i]) {
			i++
		}
	}
	f, _ := strconv.ParseFloat(s[:i], 64)
	return f, i
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func finite(f float64) bool { return !math.IsInf(f, 0) && !math.IsNaN(f) }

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
		// PHP writes an exponent as 1.0E+25 and 1.0E-5: Go drops the ".0" and pads a one-digit
		// exponent to two.
		if i := strings.IndexByte(s, 'E'); i > 0 {
			mantissa, exponent := s[:i], s[i+1:]
			if !strings.Contains(mantissa, ".") {
				mantissa += ".0"
			}
			if digits := strings.Trim(exponent, "+-"); len(digits) == 2 && digits[0] == '0' {
				exponent = exponent[:1] + digits[1:]
			}
			s = mantissa + "E" + exponent
		}
		return s
	}
	return ""
}
