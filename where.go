package countries

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// Limits on a Where call, for a path or a value that comes from outside the program.
const (
	maxPathBytes    = 512
	maxPathSegments = 32
)

// Where returns the countries of All() whose attribute at path satisfies `value` under operator.
// PHP: CountryLoader::where($key, $operator, $value).
//
// The path is dotted, as in "geo.area" or "dialling.calling_code.0". A segment of "*" takes every
// element of a list or associative array and reads the rest of the path from each, so
// "currency.*.iso_4217_code" gives ["EGP"] for Egypt; when another "*" follows, the lists are
// flattened. A country without the attribute is compared against null.
//
// The operators are those of PHP, with its conversions: = and == compare loosely (818 == "818"),
// === also requires the same type, and < > <= >= order values as PHP does.
//
//	PHP's two-argument where('capital', 'Cairo') is Where("capital", "=", "Cairo").
//
// The value is any JSON-compatible Go value. A map whose keys are the integers 0 to n-1 is a list,
// as PHP's json_decode makes of the same JSON; any other map is compared with its keys in sorted
// order, and a json.RawMessage with the order of its object, which matters to === and to < and >
// on whole arrays: PHP's arrays keep their order. A JSON number beyond the range of a double is
// ErrInvalidValue, where PHP's json_decode gives INF.
//
// An operator PHP does not know gives ErrInvalidOperator, where PHP silently compares with =; a
// path past the limits, 512 bytes or 32 segments, gives ErrInvalidPath before it is split; a
// value that is not JSON data gives ErrInvalidValue. For a path given as segments, or for the
// whole record with nil, use WherePath.
func Where(path string, operator string, value any) ([]Country, error) {
	if len(path) > maxPathBytes {
		return nil, fmt.Errorf("%w: %d bytes, at most %d", ErrInvalidPath, len(path), maxPathBytes)
	}
	return WherePath(strings.Split(path, "."), operator, value)
}

// WherePath is Where with the path already split into its segments, as PHP's where() also takes
// an array of segments. With nil segments it compares the whole record.
func WherePath(segments []string, operator string, value any) ([]Country, error) {
	if len(segments) > maxPathSegments {
		return nil, fmt.Errorf("%w: %d segments, at most %d", ErrInvalidPath, len(segments), maxPathSegments)
	}
	// The limits count the dotted path, so a segment cannot carry what the count leaves open. The
	// count stops at the first segment past the limit, and each segment is measured against what
	// is left before the count grows, so that a long segment cannot wrap it.
	size := 0
	for i, segment := range segments {
		if i > 0 {
			size++ // the dot before the segment
		}
		var ok bool
		size, ok = addPathBytes(size, len(segment))
		if !ok {
			return nil, fmt.Errorf("%w: more than %d bytes", ErrInvalidPath, maxPathBytes)
		}
	}
	if !slices.Contains(operators, operator) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidOperator, strconv.Quote(attr.Clip(operator)))
	}
	compare, err := attr.FromGo(value)
	if err != nil {
		return nil, invalidValue(err)
	}
	// The value is read once for every record it is compared with.
	operand := phpcmp.Prepare(compare)
	var out []Country
	for _, r := range all() {
		if matches, _ := operand.Match(loaderGet(r.attrs, segments), operator); matches {
			out = append(out, Country{rec: r})
		}
	}
	return out, nil
}

// addPathBytes checks the remaining budget before adding. used includes the current dot, if any.
func addPathBytes(used, segmentBytes int) (int, bool) {
	if segmentBytes > maxPathBytes-used {
		return 0, false
	}
	return used + segmentBytes, true
}

var operators = []string{"=", "==", "!=", "<>", "<", ">", "<=", ">=", "===", "!=="}

// loaderGet is CountryLoader::get(): the value of target at segments, where "*" plucks the rest of
// the path from every element and a further "*" flattens the result. A missing element gives nil.
func loaderGet(target any, segments []string) any {
	value, _ := loaderLookup(target, segments)
	return value
}

// loaderLookup is loaderGet that also reports whether the path exists: a wildcard over a scalar, or
// a segment that no array holds, is not found, while a null that an array holds is.
func loaderLookup(target any, segments []string) (any, bool) {
	first := slices.Index(segments, "*")
	if first < 0 {
		return literalLookup(target, segments)
	}
	array, found := literalLookup(target, segments[:first])
	if !found || !attr.IsArray(array) {
		return nil, false
	}
	return collapse([]any{}, array, segments[first+1:]), true
}

// literalLookup walks a path prefix with no wildcards.
func literalLookup(target any, segments []string) (any, bool) {
	for _, segment := range segments {
		v, ok := attr.Has(target, segment)
		if !ok {
			return nil, false
		}
		target = v
	}
	return target, true
}

// collapse plucks the rest of the path from an array. With another wildcard it appends the
// lists from that wildcard directly, sharing the output buffer instead of materializing
// intermediate lists. Like PHP's collapse(), it skips a branch that does not reach an array.
func collapse(values []any, array any, segments []string) []any {
	// Noncanonical path keys cannot reach collapse: the Go API accepts strings only.
	// In PHP a null segment can end the path before the next wildcard and hand a map
	// to array_merge. Here every branch that reaches the next wildcard produces a list.
	next := slices.Index(segments, "*")
	if next < 0 {
		attr.Each(array, func(_ string, value any) bool {
			item, _ := literalLookup(value, segments)
			values = append(values, item) // a missing leaf contributes null
			return true
		})
		return values
	}
	attr.Each(array, func(_ string, value any) bool {
		item, found := literalLookup(value, segments[:next])
		if found && attr.IsArray(item) {
			values = collapse(values, item, segments[next+1:])
		}
		return true
	})
	return values
}
