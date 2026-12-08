package attr

import (
	"bytes"
	"strings"
	"testing"
)

// FuzzParse feeds arbitrary bytes to the JSON decoder an application reaches through a Country's
// UnmarshalJSON and through the value of Where. It must never panic and must stay within its
// limits. A value survives a second round through JSON unchanged, with one normalization PHP has
// too: a whole negative float is written as -0, which reads back as the integer 0. So the text is
// stable from the second serialization on. The seeds are in this function.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		`{"a":1}`, `{"a":1.0}`, `{"a":-0.5e-10}`, `{"a":1e300}`, `{"a":"\ud800"}`,
		`{"a":{"b":[1,2,{"c":null}]}}`, `{"0":"20"}`, `{}`, `[]`, `{"0":"a","2":"b"}`,
		`{"a":1,"a":2}`, `{"s":"é🇪🇬\n\t"}`, `-0.0`, `{"a":-0.0}`,
		strings.Repeat(`{"a":`, 70) + "1" + strings.Repeat("}", 70),
		`{"a":` + strings.Repeat("[", 40) + strings.Repeat("]", 40) + `}`,
		`{"a":` + strings.Repeat("0,", 1000) + "0}",
	} {
		f.Add([]byte(seed))
	}
	// roundTrip parses data and writes it again. It gives no text for one near the parser's limit:
	// writing can make a value longer, by a few bytes, than the text it came from.
	roundTrip := func(t *testing.T, data []byte) []byte {
		t.Helper()
		if len(data) > MaxInput-1024 {
			return nil
		}
		v, err := ParseValue(data)
		if err != nil {
			t.Fatalf("%s does not parse back: %v", data, err)
		}
		text, err := Marshal(v)
		if err != nil {
			t.Fatalf("Marshal of a parsed value: %v", err)
		}
		return text
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		v, err := ParseValue(data)
		if err != nil {
			return
		}
		first, err := Marshal(v)
		if err != nil {
			t.Fatalf("Marshal of a parsed value: %v", err)
		}
		second := roundTrip(t, first)
		if second == nil {
			return
		}
		third := roundTrip(t, second)
		if third == nil || !bytes.Equal(second, third) {
			t.Fatalf("JSON is not stable: %s then %s then %s", first, second, third)
		}
	})
}
