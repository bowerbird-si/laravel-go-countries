// Package attr stores the attributes of a country record as the tree of values PHP's json_decode
// produces: null, bool, string, int, float, list and associative array. Every array keeps its key
// order, and an int stays an int, because PHP's current(), === and first-entry fallbacks depend on
// both.
package attr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Limits bound the work one Parse or FromGo call does, for input that comes from outside this module.
// The JSON parser is one step of json.Unmarshal, which scans the whole document first: an
// application that needs a limit on a request's size sets it where the request arrives.
const (
	// MaxInput is the most JSON text one Parse or FromGo call reads, nested json.RawMessage
	// values included.
	MaxInput = 16 << 20
	// MaxDepth is the deepest nesting Parse and FromGo accept.
	MaxDepth = 64
	// MaxNodes is the most values one Parse or FromGo call creates or reserves.
	MaxNodes = 1 << 20
)

// Errors returned by Parse and FromGo.
var (
	ErrTooLarge      = errors.New("attr: value is too large")
	ErrTooDeep       = errors.New("attr: value is nested too deeply")
	ErrUnsupported   = errors.New("attr: value is not a JSON-compatible Go value")
	ErrInvalidNumber = errors.New("attr: invalid number")
)

// A value in a tree is one of: nil, bool, string, int64, float64, []any (a list) or *Object (an
// associative array).
//
// PHP keeps lists and associative arrays in one type. Here a JSON array is a []any whose keys are
// its indexes, and a JSON object is an *Object; Has, First and Equal accept either, so code that
// reads a value never needs to know which it is. As in PHP's json_decode, a JSON object whose keys
// are 0 to n-1 in order decodes to a list, and an empty object to an empty list.

// Object is an associative array (a JSON object) that keeps its keys in insertion order.
//
// Looking a key up scans the keys while the object is small, and uses an index once it has
// indexFrom keys, so building a large object costs time in proportion to its size.
type Object struct {
	keys []string
	vals []any
	idx  map[string]int32
}

// indexFrom is the number of keys at which an Object builds its index.
const indexFrom = 32

// New returns an empty Object.
func New() *Object { return &Object{} }

// Len returns the number of keys.
func (o *Object) Len() int { return len(o.keys) }

// Keys returns the keys in order, as a fresh slice.
func (o *Object) Keys() []string { return slices.Clone(o.keys) }

// At returns the key and value at position i.
func (o *Object) At(i int) (string, any) { return o.keys[i], o.vals[i] }

// Get returns the value stored under key and whether the key exists, as PHP's array_key_exists: a
// key that exists with a null value is found.
func (o *Object) Get(key string) (any, bool) {
	if o.idx != nil {
		if i, ok := o.idx[key]; ok {
			return o.vals[i], true
		}
		return nil, false
	}
	for i, k := range o.keys {
		if k == key {
			return o.vals[i], true
		}
	}
	return nil, false
}

// position returns where key is stored, or -1 when it is not.
func (o *Object) position(key string) int {
	if o.idx != nil {
		if i, ok := o.idx[key]; ok {
			return int(i)
		}
		return -1
	}
	for i, k := range o.keys {
		if k == key {
			return i
		}
	}
	return -1
}

// Set stores value under key, keeping the key's position when it exists and appending it otherwise.
func (o *Object) Set(key string, value any) {
	if i := o.position(key); i >= 0 {
		o.vals[i] = value
		return
	}
	if o.idx == nil && len(o.keys) >= indexFrom {
		o.idx = make(map[string]int32, 2*len(o.keys))
		for i, k := range o.keys {
			o.idx[k] = int32(i)
		}
	}
	o.keys = append(o.keys, key)
	o.vals = append(o.vals, value)
	if o.idx != nil {
		o.idx[key] = int32(len(o.keys) - 1)
	}
}

// All iterates the keys and values in order.
func (o *Object) All() iter.Seq2[string, any] {
	return func(yield func(string, any) bool) {
		for i := range o.keys {
			if !yield(o.keys[i], o.vals[i]) {
				return
			}
		}
	}
}

// Clone returns a shallow copy: new key and value slices and a new index around the same values,
// so a copy that is as wide as the original is looked up as fast.
func (o *Object) Clone() *Object {
	return &Object{keys: slices.Clone(o.keys), vals: slices.Clone(o.vals), idx: maps.Clone(o.idx)}
}

// list returns the values as a list: for an object whose keys are 0 to n-1 in order, which is what
// PHP's json_decode makes a list.
func (o *Object) list() []any { return o.vals }

// isList reports whether the keys are 0 to n-1, spelled as PHP spells integer keys.
func (o *Object) isList() bool {
	for i, key := range o.keys {
		if key != strconv.Itoa(i) {
			return false
		}
	}
	return true
}

// IsArray reports whether v is a list or an associative array.
func IsArray(v any) bool {
	switch v.(type) {
	case []any, *Object:
		return true
	}
	return false
}

// Count returns the number of elements of a list or associative array, and 0 for anything else.
func Count(v any) int {
	switch x := v.(type) {
	case []any:
		return len(x)
	case *Object:
		return x.Len()
	}
	return 0
}

// Has is PHP's array_key_exists on a list or associative array. In a list, key addresses an element
// when it is the decimal form of its index, as PHP converts such string keys to integers.
func Has(v any, key string) (any, bool) {
	switch x := v.(type) {
	case []any:
		i, ok := listIndex(key, len(x))
		if !ok {
			return nil, false
		}
		return x[i], true
	case *Object:
		return x.Get(key)
	}
	return nil, false
}

// First is PHP's current(): the first element of a list or associative array, and false for an
// empty one.
func First(v any) (any, bool) {
	switch x := v.(type) {
	case []any:
		if len(x) > 0 {
			return x[0], true
		}
	case *Object:
		if len(x.vals) > 0 {
			return x.vals[0], true
		}
	}
	return nil, false
}

// Each calls fn for every element of a list or associative array in order, with the key: the index
// as a decimal string for a list, the key for an associative array. It stops when fn returns false.
func Each(v any, fn func(key string, value any) bool) {
	switch x := v.(type) {
	case []any:
		for i, item := range x {
			if !fn(strconv.Itoa(i), item) {
				return
			}
		}
	case *Object:
		for i := range x.keys {
			if !fn(x.keys[i], x.vals[i]) {
				return
			}
		}
	}
}

// String returns v as a string when it is one.
func String(v any) (string, bool) {
	s, ok := v.(string)
	return s, ok
}

// Int returns v as an integer when it is an int64: the data's integer, given whole on every
// architecture, never narrowed to the machine's int, where a value past 32 bits would wrap.
func Int(v any) (int64, bool) {
	i, ok := v.(int64)
	return i, ok
}

// Float returns v as a float when it is an int64 or a float64.
func Float(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// Strings returns the list v as strings; elements that are not strings are left out. A value that
// is not a list gives nil, and an empty list an empty, non-nil slice: PHP's null against [].
func Strings(v any) []string {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// Ints returns the list v as integers; elements that are not integers are left out. A value that
// is not a list gives nil, and an empty list an empty, non-nil slice.
func Ints(v any) []int64 {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]int64, 0, len(list))
	for _, item := range list {
		if i, ok := item.(int64); ok {
			out = append(out, i)
		}
	}
	return out
}

// listIndex parses key as a list index. PHP turns a decimal string into an integer key only when
// the string is that integer's canonical form. The digits are read in place: a key that is not an
// index costs nothing, where an error from strconv would carry a copy of the key.
//
// The value is checked before every step, against the length and against 2^31 - 1, the same on
// every architecture: a long key is refused there and cannot wrap a 32-bit int into the index of
// another element.
func listIndex(key string, length int) (int, bool) {
	if key == "" || key[0] < '0' || key[0] > '9' || length <= 0 {
		return 0, false
	}
	index := 0
	for i := 0; i < len(key); i++ {
		c := key[i]
		// The step is taken only when its result fits in 2^31 - 1.
		if c < '0' || c > '9' || index >= length || index > (math.MaxInt32-int(c-'0'))/10 {
			return 0, false
		}
		index = index*10 + int(c-'0')
	}
	if len(key) > 1 && key[0] == '0' || index >= length {
		return 0, false
	}
	return index, true
}

// IntKey reports whether PHP stores key as an integer key: the canonical spelling of an integer
// that fits in 64 bits, which leaves "-0", "05" and "1.5" as strings. array_merge() renumbers
// integer keys, and ksort() orders them by value.
func IntKey(key string) bool {
	i, err := strconv.ParseInt(key, 10, 64)
	return err == nil && strconv.FormatInt(i, 10) == key
}

// Parse decodes a JSON object into an ordered tree. Integer literals become int64 and every other
// number float64, as PHP's json_decode does; a duplicate key keeps its position and takes the last
// value; an object whose keys are 0 to n-1 in order is a list.
func Parse(data []byte) (*Object, error) {
	v, err := ParseValue(data)
	if err != nil {
		return nil, err
	}
	obj, ok := v.(*Object)
	if !ok {
		return nil, errors.New("attr: expected a JSON object")
	}
	return obj, nil
}

// ParseValue decodes any JSON document into an ordered tree, with the same rules as Parse. The
// translations of two countries and the divisions of two others are JSON arrays upstream.
func ParseValue(data []byte) (any, error) {
	return parseData(data, 0, &budget{})
}

// budget is what one Parse or FromGo call may spend: values created or reserved, and JSON text read.
// A json.RawMessage nested in a Go value spends from the same budget.
type budget struct {
	nodes int
	bytes int
}

// spend reserves n values before they are allocated, so a container whose children do not fit
// is refused before it is built. The room left is measured first: a count that would overflow the
// integer is refused as well.
func (b *budget) spend(n int) error {
	if n > MaxNodes-b.nodes {
		return ErrTooLarge
	}
	b.nodes += n
	return nil
}

// parseData decodes one JSON document inside a budget that FromGo shares with the values it holds.
func parseData(data []byte, depth int, b *budget) (any, error) {
	if len(data) > MaxInput-b.bytes {
		return nil, ErrTooLarge
	}
	b.bytes += len(data)
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseValue(dec, depth, b)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			return nil, errors.New("attr: unexpected data after the JSON value")
		}
		return nil, err
	}
	return v, nil
}

func parseValue(dec *json.Decoder, depth int, b *budget) (any, error) {
	if err := b.spend(1); err != nil {
		return nil, err
	}
	if depth > MaxDepth {
		return nil, ErrTooDeep
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			return parseObject(dec, depth, b)
		case '[':
			return parseList(dec, depth, b)
		}
		return nil, fmt.Errorf("attr: unexpected %q", t)
	case json.Number:
		return number(string(t))
	case string:
		return t, nil
	case bool, nil:
		return t, nil
	}
	return nil, fmt.Errorf("attr: unexpected token %T", tok)
}

func parseObject(dec *json.Decoder, depth int, b *budget) (any, error) {
	obj := New()
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := keyTok.(string)
		if !ok {
			return nil, errors.New("attr: invalid object key")
		}
		val, err := parseValue(dec, depth+1, b)
		if err != nil {
			return nil, err
		}
		obj.Set(key, val)
	}
	if _, err := dec.Token(); err != nil { // the closing brace
		return nil, err
	}
	if obj.isList() {
		return obj.list(), nil
	}
	return obj, nil
}

func parseList(dec *json.Decoder, depth int, b *budget) (any, error) {
	list := []any{}
	for dec.More() {
		val, err := parseValue(dec, depth+1, b)
		if err != nil {
			return nil, err
		}
		list = append(list, val)
	}
	if _, err := dec.Token(); err != nil { // the closing bracket
		return nil, err
	}
	return list, nil
}

// number reads a JSON number literal with PHP's kinds: an integer literal is an int64, anything
// else a float64. The literal must have JSON's grammar, which Go's parsers exceed: they also read a
// plus, a leading zero, underscores, hexadecimal, NaN and Inf. A number too large for a double is
// an error, where PHP's json_decode gives INF.
func number(literal string) (any, error) {
	if !jsonNumber(literal) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidNumber, Clip(literal))
	}
	if !strings.ContainsAny(literal, ".eE") {
		if i, err := strconv.ParseInt(literal, 10, 64); err == nil {
			return i, nil
		}
	}
	f, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrInvalidNumber, Clip(literal))
	}
	return f, nil
}

// jsonNumber reports whether literal is a JSON number: an optional minus, digits without a leading
// zero, an optional fraction with its digits, and an optional exponent with its digits.
func jsonNumber(literal string) bool {
	i := 0
	if i < len(literal) && literal[i] == '-' {
		i++
	}
	digits := i
	for i < len(literal) && literal[i] >= '0' && literal[i] <= '9' {
		i++
	}
	if i == digits || (literal[digits] == '0' && i-digits > 1) {
		return false
	}
	if i < len(literal) && literal[i] == '.' {
		i++
		fraction := i
		for i < len(literal) && literal[i] >= '0' && literal[i] <= '9' {
			i++
		}
		if i == fraction {
			return false
		}
	}
	if i < len(literal) && (literal[i] == 'e' || literal[i] == 'E') {
		i++
		if i < len(literal) && (literal[i] == '+' || literal[i] == '-') {
			i++
		}
		exponent := i
		for i < len(literal) && literal[i] >= '0' && literal[i] <= '9' {
			i++
		}
		if i == exponent {
			return false
		}
	}
	return i == len(literal)
}

// Marshal returns v as compact JSON: object keys keep their order, an int64 is written without a
// fraction, and a float64 as PHP's json_encode writes it with its default precision, so a whole
// one reads back as an int64, as it does in PHP.
func Marshal(v any) ([]byte, error) { return Append(nil, v) }

// Append writes v as compact JSON to dst.
func Append(dst []byte, v any) ([]byte, error) {
	switch x := v.(type) {
	case nil:
		return append(dst, "null"...), nil
	case bool:
		return strconv.AppendBool(dst, x), nil
	case string:
		return appendString(dst, x), nil
	case int64:
		return strconv.AppendInt(dst, x, 10), nil
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, fmt.Errorf("%w: %v", ErrUnsupported, x)
		}
		return appendFloat(dst, x), nil
	case []any:
		dst = append(dst, '[')
		for i, item := range x {
			if i > 0 {
				dst = append(dst, ',')
			}
			var err error
			if dst, err = Append(dst, item); err != nil {
				return nil, err
			}
		}
		return append(dst, ']'), nil
	case *Object:
		dst = append(dst, '{')
		for i := range x.keys {
			if i > 0 {
				dst = append(dst, ',')
			}
			dst = appendString(dst, x.keys[i])
			dst = append(dst, ':')
			var err error
			if dst, err = Append(dst, x.vals[i]); err != nil {
				return nil, err
			}
		}
		return append(dst, '}'), nil
	}
	return nil, fmt.Errorf("%w: %T", ErrUnsupported, v)
}

// appendFloat writes x as PHP's json_encode does with its default precision: the shortest digits
// that read back as x, in plain decimals from 1e-4 up to below 1e17, and otherwise in scientific
// notation, as 1.0e+17. A whole number has no fraction in plain decimals, and negative zero
// keeps its sign.
func appendFloat(dst []byte, x float64) []byte {
	shortest := strconv.FormatFloat(x, 'e', -1, 64) // the digits, then e and the exponent
	e := strings.IndexByte(shortest, 'e')
	digits := strings.ReplaceAll(shortest[:e], ".", "")
	exp, _ := strconv.Atoi(shortest[e+1:])
	if digits[0] == '-' {
		dst = append(dst, '-')
		digits = digits[1:]
	}
	switch {
	case exp >= 17 || exp < -4:
		dst = append(dst, digits[0], '.')
		if len(digits) == 1 {
			dst = append(dst, '0')
		} else {
			dst = append(dst, digits[1:]...)
		}
		dst = append(dst, 'e')
		if exp < 0 {
			dst = append(dst, '-')
			exp = -exp
		} else {
			dst = append(dst, '+')
		}
		return strconv.AppendInt(dst, int64(exp), 10)
	case exp >= 0:
		if whole := exp + 1; whole < len(digits) {
			dst = append(dst, digits[:whole]...)
			dst = append(dst, '.')
			return append(dst, digits[whole:]...)
		}
		dst = append(dst, digits...)
		for range exp + 1 - len(digits) {
			dst = append(dst, '0')
		}
		return dst
	default:
		dst = append(dst, '0', '.')
		for range -exp - 1 {
			dst = append(dst, '0')
		}
		return append(dst, digits...)
	}
}

// Clip shortens a text for an error message, so a long value is not repeated in full.
func Clip(s string) string {
	n := 0
	for i := range s {
		if n == 24 {
			return s[:i] + "…"
		}
		n++
	}
	return s
}

// appendString escapes only what JSON requires, so text stays readable and non-ASCII is not escaped.
func appendString(dst []byte, s string) []byte {
	const hex = "0123456789abcdef"
	dst = append(dst, '"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch c {
			case '"', '\\':
				dst = append(dst, '\\', c)
			case '\n':
				dst = append(dst, '\\', 'n')
			case '\r':
				dst = append(dst, '\\', 'r')
			case '\t':
				dst = append(dst, '\\', 't')
			case '\b':
				dst = append(dst, '\\', 'b')
			case '\f':
				dst = append(dst, '\\', 'f')
			default:
				if c < 0x20 {
					dst = append(dst, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xF])
				} else {
					dst = append(dst, c)
				}
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			dst = append(dst, `\ufffd`...)
		} else {
			dst = append(dst, s[i:i+size]...)
		}
		i += size
	}
	return append(dst, '"')
}

// ToGo returns a deep copy of v in plain Go values: map[string]any for an associative array, []any
// for a list, and the scalars as they are.
func ToGo(v any) any {
	switch x := v.(type) {
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = ToGo(item)
		}
		return out
	case *Object:
		out := make(map[string]any, len(x.keys))
		for i := range x.keys {
			out[x.keys[i]] = ToGo(x.vals[i])
		}
		return out
	}
	return v
}

// FromGo converts a Go value into a tree value. Strings, booleans, floats and integers of every
// width convert; a nil pointer, slice or map becomes null; slices and arrays become lists and maps
// with string keys become associative arrays in key order. A json.RawMessage converts as the JSON
// it holds, which keeps the order of an object's keys where a Go map cannot. Anything else, a
// non-finite float, a cycle or a value past the limits, is an error.
func FromGo(v any) (any, error) {
	return fromGo(reflect.ValueOf(v), 0, &budget{})
}

var (
	rawMessageType = reflect.TypeOf(json.RawMessage(nil))
	numberType     = reflect.TypeOf(json.Number(""))
)

func fromGo(rv reflect.Value, depth int, b *budget) (any, error) {
	if err := b.spend(1); err != nil {
		return nil, err
	}
	if depth > MaxDepth {
		return nil, ErrTooDeep
	}
	if !rv.IsValid() {
		return nil, nil
	}
	if rv.Type() == rawMessageType {
		return parseData(rv.Bytes(), depth, b)
	}
	if rv.Type() == numberType {
		// A json.Number is a JSON number literal, read as the decoder reads one. It is JSON text,
		// and spends from the call's bytes as a decoded document would.
		literal := rv.String()
		if len(literal) > MaxInput-b.bytes {
			return nil, ErrTooLarge
		}
		b.bytes += len(literal)
		return number(literal)
	}
	switch rv.Kind() {
	case reflect.Interface, reflect.Pointer:
		if rv.IsNil() {
			return nil, nil
		}
		return fromGo(rv.Elem(), depth+1, b)
	case reflect.String:
		return rv.String(), nil
	case reflect.Bool:
		return rv.Bool(), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := rv.Uint()
		if u > math.MaxInt64 {
			return nil, fmt.Errorf("%w: integer %d is too large", ErrUnsupported, u)
		}
		return int64(u), nil
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("%w: %v", ErrUnsupported, f)
		}
		return f, nil
	case reflect.Slice:
		if rv.IsNil() {
			return []any{}, nil
		}
		return fromGoList(rv, depth, b)
	case reflect.Array:
		return fromGoList(rv, depth, b)
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("%w: map with %s keys", ErrUnsupported, rv.Type().Key())
		}
		if rv.IsNil() {
			return nil, nil
		}
		if err := b.spend(rv.Len()); err != nil {
			return nil, err
		}
		keys := make([]reflect.Value, rv.Len())
		for i, key := range rv.MapKeys() {
			keys[i] = key
		}
		// A Go map has no order. When its keys are the integers 0 to n-1, it is a list, as PHP's
		// json_decode makes of the same JSON, in numeric order; any other map keeps its keys in text
		// order.
		if positions, ok := listOf(keys); ok {
			list := make([]any, len(keys))
			for i, key := range keys {
				val, err := fromGo(rv.MapIndex(key), depth+1, b)
				if err != nil {
					return nil, err
				}
				list[positions[i]] = val
			}
			return list, nil
		}
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		obj := New()
		for _, key := range keys {
			val, err := fromGo(rv.MapIndex(key), depth+1, b)
			if err != nil {
				return nil, err
			}
			obj.Set(key.String(), val)
		}
		return obj, nil
	}
	return nil, fmt.Errorf("%w: %s", ErrUnsupported, rv.Type())
}

// listOf gives the position of every key when the keys are exactly the integers 0 to n-1, each in
// its canonical spelling.
func listOf(keys []reflect.Value) ([]int, bool) {
	positions := make([]int, len(keys))
	seen := make([]bool, len(keys))
	for i, key := range keys {
		position, ok := listIndex(key.String(), len(keys))
		if !ok || seen[position] {
			return nil, false
		}
		seen[position] = true
		positions[i] = position
	}
	return positions, true
}

func fromGoList(rv reflect.Value, depth int, b *budget) (any, error) {
	// The elements are reserved before the list is allocated, so an oversized slice costs no memory.
	if err := b.spend(rv.Len()); err != nil {
		return nil, err
	}
	out := make([]any, rv.Len())
	for i := range out {
		val, err := fromGo(rv.Index(i), depth+1, b)
		if err != nil {
			return nil, err
		}
		out[i] = val
	}
	return out, nil
}

// Equal reports whether a and b hold the same values with the same types: lists in the same order,
// associative arrays with the same keys in any order.
func Equal(a, b any) bool {
	switch x := a.(type) {
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !Equal(x[i], y[i]) {
				return false
			}
		}
		return true
	case *Object:
		y, ok := b.(*Object)
		if !ok || len(x.keys) != len(y.keys) {
			return false
		}
		for i := range x.keys {
			val, ok := y.Get(x.keys[i])
			if !ok || !Equal(x.vals[i], val) {
				return false
			}
		}
		return true
	}
	return a == b
}
