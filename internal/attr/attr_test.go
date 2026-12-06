package attr

import (
	"errors"
	"strings"
	"testing"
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
