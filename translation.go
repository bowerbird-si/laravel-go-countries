package countries

import (
	"slices"
	"strconv"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// Translation is a country's common and official name in one language, one element of what PHP's
// getTranslations() and getNativeNames() return. Values are comparable.
//
// A translation marshals to the record the data holds. A record of a common and an official name is
// written with its two names in the order the record has them; a native name the application set
// in another shape is written as it holds it, and then carries a pointer, so compare such
// translations by Common and Official.
type Translation struct {
	common        string
	official      string
	officialFirst bool // the record spells the official name first
	record        *rawRecord
}

// rawRecord is a value the data holds in a shape of its own, kept for the JSON.
type rawRecord struct{ value any }

// Common returns the common name: PHP's common in a translation.
func (t Translation) Common() string { return t.common }

// Official returns the official name: PHP's official in a translation.
func (t Translation) Official() string { return t.official }

// IsZero reports whether t is the zero value, which is no translation. Go-only: PHP has no such
// method.
func (t Translation) IsZero() bool { return t.common == "" && t.official == "" && t.record == nil }

// MarshalJSON writes the record the data holds: {"common":…,"official":…} for a translation of the
// data, the record itself for a native name of another shape, and null for the zero value. Go-only:
// encoding/json calls it.
func (t Translation) MarshalJSON() ([]byte, error) {
	if t.record != nil {
		return attr.Marshal(t.record.value)
	}
	if t.IsZero() {
		return []byte("null"), nil
	}
	obj := attr.New()
	if t.officialFirst {
		obj.Set("official", t.official)
		obj.Set("common", t.common)
	} else {
		obj.Set("common", t.common)
		obj.Set("official", t.official)
	}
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
//
// A record of two empty names keeps its record: it is present, where the zero value is PHP's null.
func translationFrom(value any) Translation {
	var t Translation
	if obj, ok := value.(*attr.Object); ok {
		common, commonIsString := entryValue(obj, "common").(string)
		official, officialIsString := entryValue(obj, "official").(string)
		if obj.Len() == 2 && commonIsString && officialIsString && (common != "" || official != "") {
			first, _ := obj.At(0)
			return Translation{common: common, official: official, officialFirst: first == "official"}
		}
		t.common, t.official = asString(entryValue(obj, "common")), asString(entryValue(obj, "official"))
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

// phpArray is an array as PHP's array_merge() and ksort() see it, for the values of Translations().
type phpArray struct {
	names keyList
	ints  []bool // for each key: PHP stores it as an integer
	vals  []Translation
	next  int64
}

// merge adds the elements of v as array_merge() does: an integer key gets the next number from 0,
// whatever number it was, and a string key overrides an earlier one in place or is appended.
func (a *phpArray) merge(v any) {
	attr.Each(v, func(key string, value any) bool {
		isInt := attr.IntKey(key)
		if isInt {
			key = strconv.FormatInt(a.next, 10)
			a.next++
		}
		a.set(key, isInt, translationFrom(value))
		return true
	})
}

func (a *phpArray) set(key string, isInt bool, value Translation) {
	if i := a.names.position(key); i >= 0 {
		a.vals[i] = value
		return
	}
	a.names.add(key)
	a.ints = append(a.ints, isInt)
	a.vals = append(a.vals, value)
}

// sorted returns the pairs in the order of ksort(), which compares the keys as PHP compares
// values: numbers by value, integer keys and numeric strings alike, and the rest as text. Keys of
// one value, such as 2 and "2e0", keep their order.
func (a *phpArray) sorted() Map[Translation] {
	keys := make([]any, len(a.names.keys))
	for i, key := range a.names.keys {
		keys[i] = key
		if a.ints[i] {
			n, _ := strconv.ParseInt(key, 10, 64)
			keys[i] = n
		}
	}
	order := make([]int, len(keys))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return phpcmp.Compare(keys[i], keys[j]) })
	m := Map[Translation]{present: true}
	for _, i := range order {
		m.set(a.names.keys[i], a.vals[i])
	}
	return m
}
