package attr

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestParseKeepsOrderAndNumberKinds(t *testing.T) {
	obj, err := Parse([]byte(`{"b": 818, "a": 2.02, "list": [1, "x", null, true, {"z": 1, "y": 2}], "empty": [], "n": null}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := obj.Keys(); strings.Join(got, ",") != "b,a,list,empty,n" {
		t.Errorf("keys = %v, want the document order", got)
	}
	if v, _ := obj.Get("b"); v != int64(818) {
		t.Errorf(`"b" = %#v, want int64(818)`, v)
	}
	if v, _ := obj.Get("a"); v != 2.02 {
		t.Errorf(`"a" = %#v, want float64(2.02)`, v)
	}
	if v, ok := obj.Get("n"); !ok || v != nil {
		t.Errorf(`"n" = %#v, %v: a null value must be found`, v, ok)
	}
	if _, ok := obj.Get("missing"); ok {
		t.Error(`"missing" was found`)
	}
	list, _ := obj.Get("list")
	if got := Strings(list); len(got) != 1 || got[0] != "x" {
		t.Errorf("Strings(list) = %v, want [x]", got)
	}
	empty, _ := obj.Get("empty")
	if got := Strings(empty); got == nil || len(got) != 0 {
		t.Errorf("Strings(empty list) = %#v, want an empty non-nil slice", got)
	}
	if got := Strings(nil); got != nil {
		t.Errorf("Strings(nil) = %#v, want nil", got)
	}
}

func TestParseLimitsAndErrors(t *testing.T) {
	if _, err := Parse([]byte(`{"a":1} {"b":2}`)); err == nil {
		t.Error("trailing data was accepted")
	}
	if _, err := Parse([]byte(`[1,2]`)); err == nil {
		t.Error("a top-level array was accepted by Parse")
	}
	if _, err := Parse([]byte(`{"a":`)); err == nil {
		t.Error("truncated JSON was accepted")
	}
	deep := strings.Repeat(`{"a":`, MaxDepth+1) + "1" + strings.Repeat("}", MaxDepth+1)
	if _, err := Parse([]byte(deep)); !errors.Is(err, ErrTooDeep) {
		t.Errorf("deep document: %v, want ErrTooDeep", err)
	}
	if _, err := ParseValue([]byte(`[{"a":1},{"b":2}]`)); err != nil {
		t.Errorf("ParseValue of an array: %v", err)
	}
}

func TestParseDuplicateKeyKeepsPosition(t *testing.T) {
	obj, err := Parse([]byte(`{"a": 1, "b": 2, "a": 3}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := obj.Keys(); strings.Join(got, ",") != "a,b" {
		t.Errorf("keys = %v, want a,b", got)
	}
	if v, _ := obj.Get("a"); v != int64(3) {
		t.Errorf(`"a" = %#v, want the last value 3`, v)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	src := `{"name":"Egypt \u0026 \"more\"","emoji":"🇪🇬","area":1002450,"lat":"26.756103515625","list":[1,"a",null],"nested":{"k":false}}`
	obj, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Parse(out)
	if err != nil {
		t.Fatalf("Marshal wrote invalid JSON %s: %v", out, err)
	}
	if !Equal(obj, again) {
		t.Errorf("round trip changed the value: %s", out)
	}
	if strings.Contains(string(out), `\u`) || strings.Contains(string(out), `\\u0026`) {
		t.Errorf("Marshal escaped more than JSON requires: %s", out)
	}
	if !strings.Contains(string(out), `"name":"Egypt & \"more\""`) {
		t.Errorf("Marshal = %s", out)
	}
	if _, err := Marshal(complex(1, 2)); !errors.Is(err, ErrUnsupported) {
		t.Errorf("Marshal of a complex: %v, want ErrUnsupported", err)
	}
}

func TestHasFirstAndEachOnListsAndObjects(t *testing.T) {
	obj := New()
	obj.Set("x", int64(1))
	for _, target := range []any{[]any{"a", "b"}, obj} {
		if !IsArray(target) {
			t.Errorf("IsArray(%#v) = false", target)
		}
	}
	list := []any{"a", "b"}
	if v, ok := Has(list, "0"); !ok || v != "a" {
		t.Errorf(`Has(list, "0") = %#v, %v`, v, ok)
	}
	for _, key := range []string{"00", "-1", "2", "x", "+0"} {
		if _, ok := Has(list, key); ok {
			t.Errorf(`Has(list, %q) found an element`, key)
		}
	}
	if v, ok := First(list); !ok || v != "a" {
		t.Errorf("First(list) = %#v, %v", v, ok)
	}
	if _, ok := First([]any{}); ok {
		t.Error("First of an empty list found an element")
	}
	if _, ok := First(nil); ok {
		t.Error("First of nil found an element")
	}
	if Count(obj) != 1 || Count(nil) != 0 {
		t.Error("Count is wrong")
	}
	var keys []string
	Each([]any{"a"}, func(key string, _ any) bool { keys = append(keys, key); return true })
	Each(obj, func(key string, _ any) bool { keys = append(keys, key); return false })
	Each(nil, func(key string, _ any) bool { keys = append(keys, "nil"); return true })
	if strings.Join(keys, ",") != "0,x" {
		t.Errorf("Each visited %v, want 0,x", keys)
	}
}

// A list's index is read without wrapping, on every architecture: a key past 2^31 - 1 names no
// element, where its digits could wrap a 32-bit int into another element's index, and a map whose
// keys are not 0 to n-1 stays a map. The bound is the same on a 64-bit int, so this fails here too
// when it depends on the architecture.
func TestListIndexDoesNotWrap(t *testing.T) {
	list := []any{"a", "b", "c"}
	for key, want := range map[string]any{"0": "a", "2": "c"} {
		if v, ok := Has(list, key); !ok || v != want {
			t.Errorf("Has(list, %q) = %#v, %v; want %q", key, v, ok, want)
		}
	}
	if i, ok := listIndex("2147483646", math.MaxInt); !ok || i != 2147483646 {
		t.Errorf("listIndex(\"2147483646\", MaxInt) = %d, %v; want 2147483646, the last key below 2^31 - 1 that fits every int", i, ok)
	}
	for _, key := range []string{"3", "00", "01", "+1", "1x"} {
		if v, ok := Has(list, key); ok {
			t.Errorf("Has(list, %q) found %#v", key, v)
		}
	}
	for _, key := range []string{
		"2147483648", "4294967295", "4294967296", "4294967298", "9223372036854775807",
		"9223372036854775808", strings.Repeat("9", 80), "0" + strings.Repeat("0", 40) + "2",
	} {
		if v, ok := Has(list, key); ok {
			t.Errorf("Has(list, %q) found %#v", key, v)
		}
		if i, ok := listIndex(key, math.MaxInt); ok {
			t.Errorf("listIndex(%q, MaxInt) = %d, %v: a key past 2^31 - 1 names no element on any architecture", key, i, ok)
		}
	}
	// A Go map is a list only when its keys are 0 to n-1: a key that would wrap into one of them
	// does not make it one.
	v, err := FromGo(map[string]any{"4294967296": "x", "0": "y"})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := Marshal(v); string(b) != `{"0":"y","4294967296":"x"}` {
		t.Errorf("a map with a key past 2^31 - 1 = %s, want the map in text order", b)
	}
	if v, err := FromGo(map[string]any{"1": "b", "0": "a"}); err != nil {
		t.Fatal(err)
	} else if b, _ := Marshal(v); string(b) != `["a","b"]` {
		t.Errorf("a map keyed 0 to n-1 = %s, want the list", b)
	}
	if _, ok := listIndex("1000000000000000000000000", 3); ok {
		t.Error("a long key found an index of a list of three")
	}
	if _, ok := Has(list, "0x10"); ok {
		t.Error(`Has(list, "0x10") found an element`)
	}
}

// Int and Ints give the data's integer whole, as an int64, on every architecture: a value past
// 32 bits is never narrowed to the machine's int, where it would wrap on a 32-bit one.
func TestIntKeepsTheDataWhole(t *testing.T) {
	if v, ok := Int(int64(4294967297)); !ok || v != 4294967297 {
		t.Errorf("Int(int64(4294967297)) = %d, %v; want 4294967297", v, ok)
	}
	if _, ok := Int(1.5); ok {
		t.Error("Int(1.5) reports an integer")
	}
	if got := Ints([]any{int64(1), int64(4294967298), "x", nil}); len(got) != 2 || got[0] != 1 || got[1] != 4294967298 {
		t.Errorf("Ints = %v, want [1 4294967298]", got)
	}
	if Ints("x") != nil || Ints([]any{}) == nil || len(Ints([]any{})) != 0 {
		t.Error("Ints of a value that is not a list gives nil, and of an empty list an empty slice")
	}
}

func TestToGoAndFromGo(t *testing.T) {
	obj, err := Parse([]byte(`{"a":[1,2],"b":{"c":"d"}}`))
	if err != nil {
		t.Fatal(err)
	}
	goValue := ToGo(obj).(map[string]any)
	if goValue["a"].([]any)[1] != int64(2) || goValue["b"].(map[string]any)["c"] != "d" {
		t.Errorf("ToGo = %#v", goValue)
	}
	goValue["b"].(map[string]any)["c"] = "changed"
	if v, _ := obj.Get("b"); v.(*Object).keys[0] != "c" {
		t.Error("unexpected key order")
	} else if inner, _ := v.(*Object).Get("c"); inner != "d" {
		t.Error("ToGo did not copy: a change reached the tree")
	}

	type code string
	got, err := FromGo(map[string]any{"b": 2, "a": []any{code("X"), true, nil, uint8(7)}})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := Parse([]byte(`{"a":["X",true,null,7],"b":2}`))
	if !Equal(got, want) {
		t.Errorf("FromGo = %s, want keys in sorted order", func() string { b, _ := Marshal(got); return string(b) }())
	}
	var nilSlice []string
	var nilMap map[string]int
	got, err = FromGo([]any{nilSlice, nilMap, []string(nil), [2]int{1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	items := got.([]any)
	empty := func(v any) bool { list, ok := v.([]any); return ok && list != nil && len(list) == 0 }
	if !empty(items[0]) || items[1] != nil || !empty(items[2]) || len(items[3].([]any)) != 2 {
		t.Errorf("nil and array conversion = %#v", items)
	}
}

func TestFromGoRejects(t *testing.T) {
	cycle := []any{nil}
	cycle[0] = cycle
	for name, value := range map[string]any{
		"struct":       struct{ A int }{1},
		"NaN":          nan(),
		"inf":          inf(),
		"func":         func() {},
		"chan":         make(chan int),
		"int map keys": map[int]string{1: "a"},
		"uint64 > max": uint64(1 << 63),
		"cycle":        cycle,
		"complex":      complex(1, 1),
		"too many":     make([]int, MaxNodes+1),
	} {
		if _, err := FromGo(value); !errors.Is(err, ErrUnsupported) && !errors.Is(err, ErrTooLarge) && !errors.Is(err, ErrTooDeep) {
			t.Errorf("%s: %v, want an error", name, err)
		}
	}
	deep := any(int64(1))
	for range MaxDepth {
		deep = []any{deep}
	}
	if _, err := FromGo(deep); !errors.Is(err, ErrTooDeep) {
		t.Errorf("deep value: %v, want ErrTooDeep", err)
	}
}

// PHP's json_decode makes a list of an object whose keys are 0 to n-1, and of an empty object; any
// other object stays an associative array.
func TestParseMakesListsAsPHPDecodesThem(t *testing.T) {
	for doc, want := range map[string]any{
		`{"0":"20"}`:                   []any{"20"},
		`{}`:                           []any{},
		`{"0":"a","1":"b"}`:            []any{"a", "b"},
		`{"0":"a","1":"b","c":"d"}`:    object("c", "d", "0", "a", "1", "b"),
		`{"0":"a","2":"b"}`:            object("0", "a", "2", "b"),
		`{"1":"x"}`:                    object("1", "x"),
		`{"00":"x"}`:                   object("00", "x"),
		`{"0":{"k":"v"},"1":[1,true]}`: []any{object("k", "v"), []any{int64(1), true}},
	} {
		v, err := ParseValue([]byte(doc))
		if err != nil {
			t.Fatalf("%s: %v", doc, err)
		}
		if !Equal(v, want) {
			t.Errorf("ParseValue(%s) = %s, want %s", doc, Show(v), Show(want))
		}
	}
	v, err := ParseValue([]byte(`{"0":"20"}`))
	if _, isList := v.([]any); err != nil || !isList {
		t.Errorf(`an object with the keys 0 to n-1 is a %T, want a list`, v)
	}
}

// object is an associative array of key-value pairs.
func object(pairs ...string) *Object {
	obj := New()
	for i := 0; i+1 < len(pairs); i += 2 {
		obj.Set(pairs[i], pairs[i+1])
	}
	return obj
}

// A float is written as PHP's json_encode writes it: a whole one without a fraction, plain decimals
// from 1e-4 up to below 1e17, and scientific notation beyond, as 1.0e+17. A literal with a fraction
// reads back as a float, as PHP's json_decode reads it.
func TestFloatsFollowPHPsJSON(t *testing.T) {
	for doc, want := range map[string]any{"1.0": 1.0, "1": int64(1), "1.5": 1.5, "20.0": 20.0, "1e2": 100.0} {
		if v, err := ParseValue([]byte(doc)); err != nil || v != want {
			t.Errorf("ParseValue(%s) = %#v, %v, want %#v", doc, v, err, want)
		}
	}
	for value, want := range map[float64]string{
		1.0: "1", 20.0: "20", 1.5: "1.5", 1000000.0: "1000000", 1e15: "1000000000000000", 1e16: "10000000000000000",
		1e17: "1.0e+17", 1e21: "1.0e+21", 1e-4: "0.0001", 1e-5: "1.0e-5", 0.001: "0.001", 2.5e-7: "2.5e-7",
		3.0e-5: "3.0e-5", math.Copysign(0, -1): "-0", 123456789012345678.0: "1.2345678901234568e+17",
		-1000000.0: "-1000000", 999999999999999.0: "999999999999999", 123456.789: "123456.789", 1.0e100: "1.0e+100",
	} {
		if got, err := Marshal(value); err != nil || string(got) != want {
			t.Errorf("Marshal(%v) = %s, %v, want %s", value, got, err, want)
		}
	}
}

// Building a large object costs time in proportion to its size: every key is found through the
// index the object keeps from indexFrom keys on. A builder that scans the keys for each Set takes
// seconds for this document.
func TestLargeObjectsStayQuick(t *testing.T) {
	const keys = 1 << 16
	doc := &strings.Builder{}
	doc.WriteByte('{')
	for i := range keys {
		if i > 0 {
			doc.WriteByte(',')
		}
		fmt.Fprintf(doc, `"k%08d":%d`, i, i)
	}
	doc.WriteByte('}')
	start := time.Now()
	obj, err := Parse([]byte(doc.String()))
	if elapsed := time.Since(start); err != nil || elapsed > 2*time.Second {
		t.Fatalf("parsing %d keys took %v: %v", keys, elapsed, err)
	}
	if obj.idx == nil {
		t.Error("a large object keeps no index")
	}
	for _, i := range []int{0, keys / 2, keys - 1} {
		if v, ok := obj.Get(fmt.Sprintf("k%08d", i)); !ok || v != int64(i) {
			t.Errorf("key %d = %#v, %v", i, v, ok)
		}
	}
	if _, ok := obj.Get("k99999999"); ok {
		t.Error("a key that is not there was found")
	}
	// On an indexed object, Set keeps the position of a key that exists and appends a new one.
	obj.Set("k00000000", "again")
	obj.Set("new", int64(1))
	first, _ := obj.At(0)
	last, _ := obj.At(obj.Len() - 1)
	if v, _ := obj.Get("k00000000"); first != "k00000000" || v != "again" || last != "new" || obj.Len() != keys+1 {
		t.Errorf("after Set: first %q = %v, last %q, len %d", first, v, last, obj.Len())
	}
	// A clone keeps its index and answers the same; what is set on it stays indexed.
	clone := obj.Clone()
	if clone.idx == nil {
		t.Error("a clone loses the index")
	}
	clone.Set("k00000001", "changed")
	if _, ok := clone.idx["k00000001"]; !ok {
		t.Error("a key set on a clone is not in its index")
	}
	if v, ok := clone.Get("k00000000"); !ok || v != "again" {
		t.Errorf("the clone's first key = %#v, %v", v, ok)
	}
}

// One FromGo or Parse call has one budget: a slice's elements are reserved before it is copied, a
// json.RawMessage shares the budget of values and bytes with the values around it, and a cycle
// reserves at every level until the budget or the depth is spent.
func TestFromGoHasOneBudget(t *testing.T) {
	var huge [MaxNodes + 1]struct{}
	if _, err := FromGo(huge[:]); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a slice of MaxNodes + 1 elements: %v, want ErrTooLarge", err)
	}
	half := "[" + strings.TrimSuffix(strings.Repeat("0,", MaxNodes/2+1), ",") + "]"
	if _, err := FromGo(json.RawMessage(half)); err != nil {
		t.Fatalf("half the budget alone: %v", err)
	}
	if _, err := FromGo([]any{json.RawMessage(half), json.RawMessage(half)}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("two halves in one list: %v, want ErrTooLarge", err)
	}
	// Nine megabytes of JSON text fit alone; two do not fit in one call.
	text := `{"a":"` + strings.Repeat("x", 9<<20) + `"}`
	if _, err := FromGo(json.RawMessage(text)); err != nil {
		t.Fatalf("nine megabytes alone: %v", err)
	}
	if _, err := FromGo([]any{json.RawMessage(text), json.RawMessage(text)}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("two times nine megabytes in one list: %v, want ErrTooLarge", err)
	}
	// A cycle that refers to itself through a wide slice is refused by the budget, not by the depth.
	cycle := make([]any, MaxNodes/2)
	cycle[0] = cycle
	if _, err := FromGo(cycle); !errors.Is(err, ErrTooLarge) && !errors.Is(err, ErrTooDeep) {
		t.Errorf("a cycle through a wide slice: %v, want ErrTooLarge or ErrTooDeep", err)
	}
	// A slice of empty structs has no backing store, so its length alone can be past any allocation.
	// The budget measures the room left before it counts, and refuses it.
	if _, err := FromGo(make([]struct{}, int(^uint(0)>>1))); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a slice of as many empty structs as an int holds: %v, want ErrTooLarge", err)
	}
	spent := &budget{nodes: MaxNodes}
	if spent.spend(int(^uint(0)>>1)) != ErrTooLarge || spent.spend(1) != ErrTooLarge || spent.spend(0) != nil {
		t.Error("a spent budget must refuse any count but zero")
	}
}

// A Go map has no order. When its keys are the integers 0 to n-1, FromGo makes the list that PHP's
// json_decode makes of the same JSON; any other map is an associative array in text order, and an
// empty map is an empty list.
func TestFromGoMakesListsOfIntegerKeys(t *testing.T) {
	numbered := map[string]any{"10": "k", "2": "c", "0": "a", "1": "b", "3": "d", "4": "e", "5": "f", "6": "g", "7": "h", "8": "i", "9": "j"}
	got, err := FromGo(numbered)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := Marshal(got); string(b) != `["a","b","c","d","e","f","g","h","i","j","k"]` {
		t.Errorf("a map keyed 0 to 10 = %s, want a list in numeric order", b)
	}
	for name, want := range map[string]*Object{
		`{"1":"b","x":"c","0":"a"}`: object("0", "a", "1", "b", "x", "c"),
		`{"1":"b"}`:                 object("1", "b"),
	} {
		var value map[string]any
		if err := json.Unmarshal([]byte(name), &value); err != nil {
			t.Fatal(err)
		}
		got, err := FromGo(value)
		if err != nil || !Equal(got, want) {
			b, _ := Marshal(got)
			t.Errorf("the map %s = %s, %v; want an object in text order", name, b, err)
		}
	}
	got, _ = FromGo(map[string]any{})
	if list, ok := got.([]any); !ok || list == nil || len(list) != 0 {
		t.Errorf("an empty map = %#v, want an empty list", got)
	}
}

// A key is an integer key when it is the canonical spelling of an integer that fits in 64 bits:
// such keys are renumbered by array_merge(), where "05" and "-0" stay strings.
func TestIntKey(t *testing.T) {
	for key, want := range map[string]bool{"0": true, "20": true, "-2": true, "-0": false, "05": false, "+7": false, "1.5": false, "1e3": false,
		"9223372036854775807": true, "-9223372036854775808": true, "9223372036854775808": false, "": false, "a": false} {
		if got := IntKey(key); got != want {
			t.Errorf("IntKey(%q) = %v, want %v", key, got, want)
		}
	}
}

// A json.Number is a JSON number literal, read as the decoder reads one: an integer literal is an
// int64, the rest a float64, and only JSON's grammar is accepted, where Go's parsers also read a
// plus, a leading zero, underscores, hexadecimal, NaN and Inf. The literal is JSON text and spends
// from the call's bytes.
func TestFromGoReadsJSONNumbers(t *testing.T) {
	got, err := FromGo([]any{json.Number("7"), json.Number("-0"), json.Number("7.5"), json.Number("1e2"), json.Number("1E+5"), json.Number("-2.5e-3"), json.Number("12345678901234567890")})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := Marshal(got); string(b) != `[7,0,7.5,100,100000,-0.0025,1.2345678901234567e+19]` {
		t.Errorf("json.Number values = %s", b)
	}
	if list := got.([]any); list[0] != int64(7) || list[3] != 100.0 || list[6] != 1.2345678901234567e+19 {
		t.Errorf("json.Number values = %#v: an integer literal is an int64", list)
	}
	for _, literal := range []string{"7x", "", "+1", "01", "-01", "1_000", "0x1p0", "0x10", "NaN", "Inf", "-Inf", "Infinity", "1.", ".5", "1e", "1e+", "--1", "1e309", "-"} {
		if _, err := FromGo(json.Number(literal)); !errors.Is(err, ErrInvalidNumber) {
			t.Errorf("json.Number(%q) gave %v, want ErrInvalidNumber", literal, err)
		}
	}
	// The literal's bytes are the call's: a literal past the budget is refused before it is read,
	// and two halves of the budget do not fit in one call.
	if _, err := FromGo(json.Number(strings.Repeat("1", MaxInput+1))); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a literal past the budget gave %v, want ErrTooLarge", err)
	}
	half := "0." + strings.Repeat("0", MaxInput/2+8) // zero, spelled at length: within the budget alone
	if v, err := FromGo(json.Number(half)); err != nil || v != 0.0 {
		t.Errorf("a literal of half the budget alone gave %v, %v", v, err)
	}
	if _, err := FromGo([]any{json.Number(half), json.Number(half)}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("two literals of half the budget in one call gave %v, want ErrTooLarge", err)
	}
}

// An error message names a long value by its start only.
func TestErrorsClipLongValues(t *testing.T) {
	long := strings.Repeat("1", 5000) + "x"
	_, err := ParseValue([]byte(`{"a":` + long + `}`))
	if err == nil || len(err.Error()) > 80 {
		t.Errorf("an invalid number of 5000 digits: %v", err)
	}
	if got := Clip(long); len(got) != len("…")+24 {
		t.Errorf("clip keeps %d bytes", len(got))
	}
}

// Show returns v as JSON, for messages.
func Show(v any) string {
	b, _ := Marshal(v)
	return string(b)
}
