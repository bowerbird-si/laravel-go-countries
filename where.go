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
		if len(segment) > maxPathBytes-size {
			return nil, fmt.Errorf("%w: more than %d bytes", ErrInvalidPath, maxPathBytes)
		}
		size += len(segment)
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
	for len(segments) > 0 {
		segment := segments[0]
		segments = segments[1:]
		if segment == "*" {
			if !attr.IsArray(target) {
				return nil, false
			}
			result := pluck(target, segments)
			if slices.Contains(segments, "*") {
				return collapse(result), true
			}
			return result, true
		}
		v, ok := attr.Has(target, segment)
		if !ok {
			return nil, false
		}
		target = v
	}
	return target, true
}

// pluck is CountryLoader::pluck(): the rest of the path read from every element of array.
func pluck(array any, segments []string) []any {
	results := []any{}
	attr.Each(array, func(_ string, item any) bool {
		results = append(results, loaderGet(item, segments))
		return true
	})
	return results
}

// collapse is CountryLoader::collapse() for what pluck() hands it: PHP's array_merge over lists,
// which joins them. A value that is not an array is skipped, as there.
func collapse(lists []any) any {
	values := []any{}
	for _, item := range lists {
		if !attr.IsArray(item) {
			continue
		}
		attr.Each(item, func(_ string, value any) bool {
			values = append(values, value)
			return true
		})
	}
	return values
}
