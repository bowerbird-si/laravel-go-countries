package countries

import (
	"encoding/json"
	"iter"
	"slices"
	"strings"
)

// Map is an ordered, read-only map: what PHP returns for an associative array. Keys keeps the
// data's order, Get looks one up, and All iterates the pairs in that order. The type and its
// methods are the port's own: PHP returns an array and reads it with array syntax.
//
// The zero Map is the absence of a map, as PHP's null: it has no pairs and marshals to null. A map
// the data holds but that is empty has no pairs either, and marshals as the data has it: {} for an
// object, [] for the empty list that stands in for one.
type Map[V any] struct {
	keys    keyList
	vals    []V
	present bool
	list    bool
}

// Len returns the number of pairs. Go-only: PHP has no such method, it counts the array.
func (m Map[V]) Len() int { return len(m.keys.keys) }

// Get returns the value stored under key, exactly as the key is spelled, and whether it exists.
// Go-only: PHP has no such method, it indexes the array.
func (m Map[V]) Get(key string) (V, bool) {
	if i := m.keys.position(key); i >= 0 {
		return m.vals[i], true
	}
	var zero V
	return zero, false
}

// First returns the first pair, in the data's order: PHP's current().
func (m Map[V]) First() (string, V, bool) {
	var zero V
	if len(m.keys.keys) == 0 {
		return "", zero, false
	}
	return m.keys.keys[0], m.vals[0], true
}

// Keys returns the keys in order, as a fresh slice. Go-only: PHP has no such method; its
// array_keys() gives the same.
func (m Map[V]) Keys() []string { return slices.Clone(m.keys.keys) }

// All iterates the keys and values in order, as PHP's foreach does.
func (m Map[V]) All() iter.Seq2[string, V] {
	return func(yield func(string, V) bool) {
		for i := range m.keys.keys {
			if !yield(m.keys.keys[i], m.vals[i]) {
				return
			}
		}
	}
}

// MarshalJSON writes the map as a JSON object whose keys keep their order, as the data has it, as
// a JSON array for a map the data holds as a list, and null for the zero Map. Go-only:
// encoding/json calls it.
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
	for i := range m.keys.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		if !m.list {
			key, err := json.Marshal(m.keys.keys[i])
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
	if i := m.keys.position(key); i >= 0 {
		m.vals[i] = value
	} else {
		m.keys.add(key)
		m.vals = append(m.vals, value)
	}
	m.present = true
}

// indexFrom is the number of keys at which a keyList builds its index.
const indexFrom = 32

// keyList is a list of unique keys in the order they were added. It scans the list while the list
// is short and keeps an index from indexFrom keys on, so a map of a record with many keys is built
// in time proportional to its size.
type keyList struct {
	keys []string
	idx  map[string]int32
}

// position returns where key is stored, or -1 when it is not there.
func (l *keyList) position(key string) int {
	if l.idx != nil {
		if i, ok := l.idx[key]; ok {
			return int(i)
		}
		return -1
	}
	return slices.Index(l.keys, key)
}

// add appends a key that is not in the list.
func (l *keyList) add(key string) {
	if l.idx == nil {
		if len(l.keys) < indexFrom {
			l.keys = append(l.keys, key)
			return
		}
		l.idx = make(map[string]int32, 2*len(l.keys))
		for i, k := range l.keys {
			l.idx[k] = int32(i)
		}
	}
	l.idx[key] = int32(len(l.keys))
	l.keys = append(l.keys, key)
}
