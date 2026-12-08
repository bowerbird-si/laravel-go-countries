// Package phpcmp compares the values of an attribute tree the way PHP 8's comparison operators do.
// CountryLoader::where() passes them to ==, ===, <, >, <=, >= and !=, so the port needs PHP's
// conversions: null against "" and "0", numeric strings, bools against arrays.
//
// Every rule here was derived from PHP's observable behaviour, running PHP 8.5.12 against the
// package; nothing is translated from the interpreter's sources. The comparison matrix of the
// shared fixtures holds the answers the rules must reproduce.
package phpcmp

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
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
// are incomparable are neither less nor greater whatever the operand order. A value that is
// compared with many records goes through Prepare.
func Match(retrieved, value any, operator string) (bool, error) {
	o := Prepare(value)
	return o.Match(retrieved, operator)
}

// Operand is a value prepared for comparison with many records, as Where compares its value with
// every country: its text is read as a number once, and so is the text of each element of an
// array, when it is first compared.
type Operand struct {
	value any
	text  numeral
	isNum bool
	num   any        // the number the text spells, boxed once
	keys  []string   // of an array: its keys, collected on first use
	items []*Operand // of an array: the element under each key, prepared on first use
}

// Prepare reads value for comparison with many records.
func Prepare(value any) Operand {
	o := Operand{value: value}
	if s, ok := value.(string); ok {
		o.text, o.isNum = readNumeral(s)
		if o.isNum {
			o.num = o.text.number()
		}
	}
	return o
}

// Value returns the operand as it was given.
func (o *Operand) Value() any { return o.value }

// item returns the operand for the element under key of an array operand, read on first use, and
// nil when the operand is not an array or has no such key.
func (o *Operand) item(key string) *Operand {
	if o == nil || !attr.IsArray(o.value) {
		return nil
	}
	if o.keys == nil {
		attr.Each(o.value, func(key string, _ any) bool {
			o.keys = append(o.keys, key)
			return true
		})
		o.items = make([]*Operand, len(o.keys))
	}
	i := slices.Index(o.keys, key)
	if i < 0 {
		return nil
	}
	if o.items[i] == nil {
		element, _ := attr.Has(o.value, key)
		prepared := Prepare(element)
		o.items[i] = &prepared
	}
	return o.items[i]
}

// Match is Match with the value prepared once.
func (o *Operand) Match(retrieved any, operator string) (bool, error) {
	switch operator {
	case "=", "==":
		return o.Compare(retrieved) == 0, nil
	case "!=", "<>":
		return o.Compare(retrieved) != 0, nil
	case "===":
		return Identical(retrieved, o.value), nil
	case "!==":
		return !Identical(retrieved, o.value), nil
	case "<":
		return o.Compare(retrieved) < 0, nil
	case "<=":
		c := o.Compare(retrieved)
		return c < 0 || c == 0, nil
	case ">":
		return o.CompareSwapped(retrieved) < 0, nil
	case ">=":
		c := o.CompareSwapped(retrieved)
		return c < 0 || c == 0, nil
	}
	return false, fmt.Errorf("%w: %q", ErrInvalidOperator, operator)
}

// Compare returns -1, 0 or 1 as PHP's < and <= see a against the operand, and unordered for a NaN.
func (o *Operand) Compare(a any) int { return compareWith(a, o.value, nil, o) }

// CompareSwapped returns the order of the operand against a: PHP's value <=> a.
func (o *Operand) CompareSwapped(a any) int { return compareWith(o.value, a, o, nil) }

// Compare returns -1, 0 or 1 as PHP's < and <= see a and b, and unordered for a NaN. Two arrays
// of the same size with different keys give 1: PHP calls them incomparable, and because it swaps
// the operands of >, they are neither less nor greater.
func Compare(a, b any) int { return compareWith(a, b, nil, nil) }

// compareWith is Compare where pa and pb, when not nil, hold a and b prepared.
func compareWith(a, b any, pa, pb *Operand) int {
	aArray, bArray := attr.IsArray(a), attr.IsArray(b)
	if aArray && bArray {
		return compareArrays(a, b, pa, pb)
	}
	if aArray || bArray {
		if !aArray {
			return -compareWith(b, a, pb, pa)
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
		return -compareWith(b, a, pb, pa)
	}
	if ka == kindNumber && kb == kindNumber {
		return compareNumbers(a, b)
	}
	if ka == kindNumber {
		return compareNumberText(a, b.(string), pb)
	}
	if kb == kindNumber {
		return -compareNumberText(b, a.(string), pa)
	}
	return compareText(a.(string), pa, b.(string), pb)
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

// compareArrays orders two arrays as PHP does: fewer elements means smaller; otherwise every key
// of a must be in b and the first pair of values that differs decides. The elements are compared
// with what was prepared for them.
func compareArrays(a, b any, pa, pb *Operand) int {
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
		if c := compareWith(va, vb, pa.item(key), pb.item(key)); c != 0 {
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

func compareNumberText(n any, s string, prepared *Operand) int {
	if prepared != nil {
		if prepared.isNum {
			return compareNumbers(n, prepared.num)
		}
	} else if num, ok := NumericString(s); ok {
		return compareNumbers(n, num)
	}
	// The number's text is built on the stack and compared from there.
	var buf [64]byte
	return compareBytesText(appendNumberString(buf[:0], n), s)
}

// compareBytesText is strings.Compare for a text held as bytes.
func compareBytesText(b []byte, s string) int {
	for i := range min(len(b), len(s)) {
		if b[i] != s[i] {
			if b[i] < s[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(b) < len(s):
		return -1
	case len(b) > len(s):
		return 1
	}
	return 0
}

func compareText(a string, pa *Operand, b string, pb *Operand) int {
	var x, y numeral
	var aNum, bNum bool
	if pa != nil {
		x, aNum = pa.text, pa.isNum // read once, for all the records
	} else {
		x, aNum = readNumeral(a)
	}
	if pb != nil {
		y, bNum = pb.text, pb.isNum
	} else {
		y, bNum = readNumeral(b)
	}
	if !aNum || !bNum {
		return strings.Compare(a, b)
	}
	return compareNumeral(a, x, b, y)
}

// PHP reads a string as a number, and orders two such strings, by rules that were read off the
// running interpreter, PHP 8.5.12. The comparison matrix of the shared fixtures pins them: the
// root package's conformance test runs thousands of pairs with the answers PHP gave.
//
// A numeric string is blanks, an optional sign, digits with an optional fraction and an optional
// exponent, and blanks. Its value is
//
//   - an integer, when it has neither a fraction nor an exponent and its digits, leading zeros
//     left out, are at most eighteen, or exactly nineteen that sort before "9223372036854775808"
//     as text or equal it under a minus. The nineteen digits are taken together with the rest of
//     the string, blanks at the end included: "-9223372036854775808" is an integer and
//     "-9223372036854775808 " is not.
//   - a double past the range of integers, on the side of its sign, when the digits are nineteen
//     that fail that test, or twenty or more. Twenty are counted before a fraction or an exponent
//     is read, so "20000000000000000000e-18", which is worth 20, is past the top as well.
//   - a double in range, for every other numeric string.
//
// Two numeric strings order as integers when both are integers and otherwise as doubles, with
// three exceptions:
//
//   - a value past the top lies beyond every integer, and one past the bottom below every one;
//   - two values past the range on one side that are equal as doubles order as text;
//   - two values equal as doubles order as text when that double is infinite.
//
// The double has lost what differs in the last two cases.

// numeral is a numeric string as PHP classifies it.
type numeral struct {
	kind   numeralKind
	digits int64   // the value of an integer
	value  float64 // the value of anything else
}

type numeralKind uint8

const (
	integer numeralKind = iota
	inRange
	pastTop
	pastBottom
)

// pastLong is the text nineteen digits are held against: one past PHP's largest integer.
const pastLong = "9223372036854775808"

// readNumeral classifies s as PHP does, and reports false when PHP does not read it as a number.
func readNumeral(s string) (n numeral, ok bool) {
	body := s
	for len(body) > 0 && isBlank(body[0]) {
		body = body[1:]
	}
	negative := len(body) > 0 && body[0] == '-'
	if len(body) > 0 && (body[0] == '-' || body[0] == '+') {
		body = body[1:]
	}
	whole := digitCount(body)
	size := whole
	if size < len(body) && body[size] == '.' {
		size++
		size += digitCount(body[size:])
	}
	point := size > whole
	if whole == 0 && (!point || size == whole+1) {
		return n, false // no digit before the point and none after it
	}
	exponent := false
	if size < len(body) && (body[size] == 'e' || body[size] == 'E') {
		after := size + 1
		if after < len(body) && (body[after] == '+' || body[after] == '-') {
			after++
		}
		if count := digitCount(body[after:]); count > 0 {
			exponent = true
			size = after + count
		}
	}
	if blankFree(body[size:]) != "" {
		return n, false // only blanks may follow the number
	}
	// Without its sign the number is a text Go reads too; one too large for a double is an
	// infinity, as in PHP.
	n.value, _ = strconv.ParseFloat(body[:size], 64)
	if negative {
		n.value = -n.value
	}
	digits := body[:whole]
	for len(digits) > 0 && digits[0] == '0' {
		digits = digits[1:]
	}
	if len(digits) >= 20 {
		n.kind = past(negative) // counted before a fraction or an exponent is read
		return n, true
	}
	if point || exponent {
		n.kind = inRange
		return n, true
	}
	n.kind = integer
	if len(digits) == 19 {
		// The digits with the rest of the string, blanks at the end included, against one past the
		// largest integer.
		if c := strings.Compare(body[whole-19:], pastLong); c > 0 || c == 0 && !negative {
			n.kind = past(negative)
		}
	}
	if n.kind == integer {
		n.digits = integerValue(negative, digits)
	}
	return n, true
}

// past is the side of the range a number of that sign lies beyond.
func past(negative bool) numeralKind {
	if negative {
		return pastBottom
	}
	return pastTop
}

// integerValue is the integer the digits spell under their sign. At most nineteen digits within
// the range come here, and the smallest integer comes as its absolute value.
func integerValue(negative bool, digits string) int64 {
	value, _ := strconv.ParseUint(digits, 10, 64) // "" reads as 0
	if negative {
		return -int64(value)
	}
	return int64(value)
}

// number is the value the string spells: an integer as an int64, anything else as a float64.
func (n numeral) number() any {
	if n.kind == integer {
		return n.digits
	}
	return n.value
}

// compareNumeral orders two numeric strings as PHP does.
func compareNumeral(a string, x numeral, b string, y numeral) int {
	if x.kind == integer && y.kind == integer {
		return cmp.Compare(x.digits, y.digits)
	}
	// Two values past the range on one side, or two of one infinite double, order as text.
	if x.kind != integer && y.kind != integer && x.value == y.value &&
		((x.kind == y.kind && x.kind != inRange) || !finite(x.value)) {
		return strings.Compare(a, b)
	}
	switch {
	case x.kind == integer && y.kind != inRange:
		return -beyond(y)
	case y.kind == integer && x.kind != inRange:
		return beyond(x)
	}
	switch {
	case x.value < y.value:
		return -1
	case x.value > y.value:
		return 1
	}
	return 0
}

// beyond is where a value that is not an integer lies against every integer.
func beyond(n numeral) int {
	if n.kind == pastBottom {
		return -1
	}
	return 1
}

// NumericString parses s as PHP's is_numeric does: optional surrounding whitespace, an optional
// sign, digits with an optional fraction and an optional exponent. An integer without a fraction
// or exponent is an int64 when it fits, and everything else a float64.
func NumericString(s string) (any, bool) {
	n, ok := readNumeral(s)
	if !ok {
		return nil, false
	}
	if n.kind == integer {
		return n.digits, true
	}
	return n.value, true
}

// blankFree returns s without the six blanks PHP allows around a number.
func blankFree(s string) string {
	start, end := 0, len(s)
	for start < end && isBlank(s[start]) {
		start++
	}
	for end > start && isBlank(s[end-1]) {
		end--
	}
	return s[start:end]
}

// digitCount is the number of digits s starts with.
func digitCount(s string) int {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return i
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isBlank(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func finite(f float64) bool { return !math.IsInf(f, 0) && !math.IsNaN(f) }

// NumberString is PHP's (string) conversion of a number: an integer in decimal, a float with the
// default precision of 14 significant digits.
func NumberString(n any) string { return string(appendNumberString(nil, n)) }

// appendNumberString writes NumberString to dst.
func appendNumberString(dst []byte, n any) []byte {
	switch x := n.(type) {
	case int64:
		return strconv.AppendInt(dst, x, 10)
	case float64:
		switch {
		case math.IsNaN(x):
			return append(dst, "NAN"...)
		case math.IsInf(x, 1):
			return append(dst, "INF"...)
		case math.IsInf(x, -1):
			return append(dst, "-INF"...)
		}
		var buf [40]byte
		s := strconv.AppendFloat(buf[:0], x, 'G', 14, 64)
		e := bytes.IndexByte(s, 'E')
		if e < 0 {
			return append(dst, s...)
		}
		// PHP writes an exponent as 1.0E+25 and 1.0E-5: Go drops the ".0" and pads a one-digit
		// exponent to two.
		mantissa, sign, digits := s[:e], s[e+1], s[e+2:]
		dst = append(dst, mantissa...)
		if !bytes.Contains(mantissa, []byte{'.'}) {
			dst = append(dst, '.', '0')
		}
		if len(digits) == 2 && digits[0] == '0' {
			digits = digits[1:]
		}
		return append(append(dst, 'E', sign), digits...)
	}
	return dst
}
