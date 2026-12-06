package attr

import (
	"bytes"
	"strings"
	"testing"
)

// FuzzParse feeds arbitrary bytes to the JSON decoder an application reaches through a Country's
// UnmarshalJSON and through the value of Where. It must never panic, must stay within its limits,
// and a value must survive a second round through JSON unchanged. The seed corpus is in
// testdata/fuzz/FuzzParse.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		`{"a":1}`, `{"a":1.0}`, `{"a":-0.5e-10}`, `{"a":1e300}`, `{"a":"\ud800"}`,
		`{"a":{"b":[1,2,{"c":null}]}}`, `{"0":"20"}`, `{}`, `[]`, `{"0":"a","2":"b"}`,
		`{"a":1,"a":2}`, `{"s":"é🇪🇬\n\t"}`,
		strings.Repeat(`{"a":`, 70) + "1" + strings.Repeat("}", 70),
		`{"a":` + strings.Repeat("[", 40) + strings.Repeat("]", 40) + `}`,
		`{"a":` + strings.Repeat("0,", 1000) + "0}",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		v, err := ParseValue(data)
		if err != nil {
			return
		}
		once, err := Marshal(v)
		if err != nil {
			t.Fatalf("Marshal of a parsed value: %v", err)
		}
		again, err := ParseValue(once)
		if err != nil {
			t.Fatalf("the marshalled value %s does not parse: %v", once, err)
		}
		twice, err := Marshal(again)
		if err != nil || !bytes.Equal(once, twice) {
			t.Fatalf("JSON is not stable: %s then %s (%v)", once, twice, err)
		}
	})
}
