package countries

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// Translation is a country's common and official name in one language, one element of what PHP's
// getTranslations() and getNativeNames() return. Values are comparable.
//
// A translation marshals to the record the data holds. A record of a common and an official name is
// written as {"common":…,"official":…}; a native name the application set in another shape is
// written as it holds it, and then carries a pointer, so compare such translations by Common and
// Official.
type Translation struct {
	common   string
	official string
	record   *rawRecord
}

// rawRecord is a value the data holds in a shape of its own, kept for the JSON.
type rawRecord struct{ value any }

// Common returns the common name: PHP's common in a translation.
func (t Translation) Common() string { return t.common }

// Official returns the official name: PHP's official in a translation.
func (t Translation) Official() string { return t.official }

// IsZero reports whether t is the zero value, which is no translation.
func (t Translation) IsZero() bool { return t.common == "" && t.official == "" && t.record == nil }

// MarshalJSON writes the record the data holds: {"common":…,"official":…} for a translation of the
// data, the record itself for a native name of another shape, and null for the zero value.
func (t Translation) MarshalJSON() ([]byte, error) {
	if t.record != nil {
		return attr.Marshal(t.record.value)
	}
	if t.IsZero() {
		return []byte("null"), nil
	}
	obj := attr.New()
	obj.Set("common", t.common)
	obj.Set("official", t.official)
	return attr.Marshal(obj)
}

// entryValue returns the value stored under key of an object, and nil for any other value or a
// missing key: what PHP's array access gives.
func entryValue(v any, key string) any {
	if obj, ok := v.(*attr.Object); ok {
		value, _ := obj.Get(key)
		return value
	}
	return nil
}

// translationFrom is one element of PHP's getTranslations() and getNativeNames(): the two names
// when the record holds them as strings, and any other record as it is. PHP returns the element
// itself, and throws a TypeError from a getter declared array for one that is not.
func translationFrom(value any) Translation {
	var t Translation
	if obj, ok := value.(*attr.Object); ok {
		t.common, t.official = asString(entryValue(obj, "common")), asString(entryValue(obj, "official"))
		_, commonIsString := entryValue(obj, "common").(string)
		_, officialIsString := entryValue(obj, "official").(string)
		if obj.Len() == 2 && commonIsString && officialIsString {
			return t
		}
	}
	if value == nil {
		return Translation{}
	}
	t.record = &rawRecord{value: value}
	return t
}

// translationMap is PHP's getNativeNames(): the record by language code, in the data's order.
func translationMap(v any) Map[Translation] {
	var m Map[Translation]
	if m.read(v) {
		attr.Each(v, func(key string, value any) bool {
			m.set(key, translationFrom(value))
			return true
		})
	}
	return m
}

// stringMap is PHP's getLanguages(): an object of strings by language code.
func stringMap(v any) Map[string] {
	var m Map[string]
	if m.read(v) {
		attr.Each(v, func(key string, value any) bool {
			m.set(key, asString(value))
			return true
		})
	}
	return m
}

// read marks m as the array v, an object or a list; it reports whether v is one.
func (m *Map[V]) read(v any) bool {
	if !attr.IsArray(v) {
		return false
	}
	_, m.list = v.([]any)
	m.present = true
	return true
}

// arrayKey is a key of a PHP array: an integer or a string, which array_merge() and ksort() treat
// differently.
type arrayKey struct {
	key   string
	isInt bool
}

// phpIntKey reports whether PHP stores key as an integer key: the canonical spelling of an integer
// that fits in 64 bits, which leaves "-0", "05" and "1.5" as strings.
func phpIntKey(key string) bool {
	i, err := strconv.ParseInt(key, 10, 64)
	return err == nil && strconv.FormatInt(i, 10) == key
}

// phpNumeric reports whether PHP reads key as a number when it compares values with its default
// flags.
func phpNumeric(key string) bool {
	s := strings.Trim(key, " \t\n\r\v\f")
	i, digits := 0, 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i, digits = i+1, digits+1
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i, digits = i+1, digits+1
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exponent := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i, exponent = i+1, exponent+1
		}
		if exponent == 0 {
			return false
		}
	}
	return i == len(s)
}

// compareKeys orders array keys as PHP's ksort() does with its default flags: two numbers, integer
// keys and numeric strings alike, by value, and anything else as text.
func compareKeys(a, b arrayKey) int {
	if (a.isInt || phpNumeric(a.key)) && (b.isInt || phpNumeric(b.key)) {
		x, _ := strconv.ParseFloat(a.key, 64)
		y, _ := strconv.ParseFloat(b.key, 64)
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	return strings.Compare(a.key, b.key)
}

// phpArray is an array as PHP's array_merge() and ksort() see it, for the values of Translations().
type phpArray struct {
	keys []arrayKey
	vals []Translation
	next int64
}

// merge adds the elements of v as array_merge() does: an integer key gets the next number from 0,
// whatever number it was, and a string key overrides an earlier one in place or is appended.
func (a *phpArray) merge(v any) {
	attr.Each(v, func(key string, value any) bool {
		isInt := phpIntKey(key)
		if isInt {
			key = strconv.FormatInt(a.next, 10)
			a.next++
		}
		a.set(arrayKey{key: key, isInt: isInt}, translationFrom(value))
		return true
	})
}

func (a *phpArray) set(key arrayKey, value Translation) {
	for i, k := range a.keys {
		if k.key == key.key {
			a.vals[i] = value
			return
		}
	}
	a.keys = append(a.keys, key)
	a.vals = append(a.vals, value)
}

// sorted returns the pairs in the order of ksort(). The sort is stable, so keys of equal value keep
// their order.
func (a *phpArray) sorted() Map[Translation] {
	order := make([]int, len(a.keys))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return compareKeys(a.keys[i], a.keys[j]) })
	m := Map[Translation]{present: true}
	for _, i := range order {
		m.set(a.keys[i].key, a.vals[i])
	}
	return m
}
