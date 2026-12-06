package countries

import "encoding/json"

import "github.com/bowerbird-si/laravel-go-countries/internal/attr"

// Translation is a country's common and official name in one language. Values are comparable.
type Translation struct {
	common   string
	official string
}

// Common returns the common name.
func (t Translation) Common() string { return t.common }

// Official returns the official name.
func (t Translation) Official() string { return t.official }

// IsZero reports whether t is the zero value, which is no translation.
func (t Translation) IsZero() bool { return t == Translation{} }

// MarshalJSON writes the translation as {"common":…,"official":…}, and null for the zero value.
func (t Translation) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(struct {
		Common   string `json:"common"`
		Official string `json:"official"`
	}{Common: t.common, Official: t.official})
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

// translationMap is PHP's getNativeNames(): an object of {common, official} by language code.
func translationMap(v any) Map[Translation] {
	var m Map[Translation]
	if m.read(v) {
		attr.Each(v, func(key string, value any) bool {
			m.set(key, Translation{
				common:   asString(entryValue(value, "common")),
				official: asString(entryValue(value, "official")),
			})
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
