package countries

import (
	"encoding/json"
	"iter"
	"slices"
	"strings"
)

// Map is an ordered, read-only map: what PHP returns for an associative array. Keys keeps the
// data's order, Get looks one up, and All iterates the pairs in that order.
//
// The zero Map is the absence of a map, as PHP's null: it has no pairs and marshals to null. A map
// the data holds but that is empty has no pairs either, and marshals as the data has it: {} for an
// object, [] for the empty list that stands in for one.
type Map[V any] struct {
	keys    []string
	vals    []V
	present bool
	list    bool
}

// Len returns the number of pairs.
func (m Map[V]) Len() int { return len(m.keys) }

// Get returns the value stored under key, exactly as the key is spelled, and whether it exists.
func (m Map[V]) Get(key string) (V, bool) {
	for i, k := range m.keys {
		if k == key {
			return m.vals[i], true
		}
	}
	var zero V
	return zero, false
}

// First returns the first pair, in the data's order.
func (m Map[V]) First() (string, V, bool) {
	var zero V
	if len(m.keys) == 0 {
		return "", zero, false
	}
	return m.keys[0], m.vals[0], true
}

// Keys returns the keys in order, as a fresh slice.
func (m Map[V]) Keys() []string { return slices.Clone(m.keys) }

// All iterates the keys and values in order.
func (m Map[V]) All() iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		for i := range m.keys {
			if !yield(m.keys[i], m.vals[i]) {
				return
			}
		}
	}
}

// MarshalJSON writes the map as a JSON object whose keys keep their order, as the data has it, and
// null for the zero Map.
func (m Map[V]) MarshalJSON() ([]byte, error) {
	if !m.present {
		return []byte("null"), nil
	}
	start, end := byte('{'), byte('}')
	if m.list {
		start, end = '[', ']'
	}
	var b strings.Builder
	b.WriteByte(start)
	for i := range m.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		if !m.list {
			key, err := json.Marshal(m.keys[i])
			if err != nil {
				return nil, err
			}
			b.Write(key)
			b.WriteByte(':')
		}
		value, err := json.Marshal(m.vals[i])
		if err != nil {
			return nil, err
		}
		b.Write(value)
	}
	b.WriteByte(end)
	return []byte(b.String()), nil
}

// set stores a pair, keeping an existing key's position.
func (m *Map[V]) set(key string, value V) {
	m.present = true
	for i, k := range m.keys {
		if k == key {
			m.vals[i] = value
			return
		}
	}
	m.keys = append(m.keys, key)
	m.vals = append(m.vals, value)
}

// sortKeys orders the pairs by key, as PHP's ksort does for string keys.
func (m *Map[V]) sortKeys() {
	index := make(map[string]int, len(m.keys))
	for i, key := range m.keys {
		index[key] = i
	}
	slices.Sort(m.keys)
	vals := make([]V, len(m.keys))
	for i, key := range m.keys {
		vals[i] = m.vals[index[key]]
	}
	m.vals = vals
}
