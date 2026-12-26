package mergo_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"dario.cat/mergo"
)

type issue303FailInt struct{ err error }

func (f issue303FailInt) Transformer(typ reflect.Type) func(reflect.Value, reflect.Value) error {
	if typ != reflect.TypeOf(0) {
		return nil
	}
	return func(reflect.Value, reflect.Value) error { return f.err }
}

func TestIssue303RecursiveErrors(t *testing.T) {
	type field struct{ Value int }
	type dynamic struct{ Value any }
	type pointer struct{ Value *int }
	a, b := 1, 2
	want := errors.New("integer transformer failed")
	for _, tc := range []struct {
		name     string
		fn       func(any, any, ...func(*mergo.Config)) error
		dst, src any
		deepCopy bool
	}{
		{"map value", mergo.Merge, &map[string]field{"x": {1}}, map[string]field{"x": {2}}, false},
		{"map slice", mergo.Merge, &map[string][]int{"x": {1}}, map[string][]int{"x": {2}}, true},
		{"slice", mergo.Merge, &[]int{1}, []int{2}, true},
		{"pointer", mergo.Merge, &pointer{&a}, pointer{&b}, false},
		{"interfaces", mergo.Merge, &dynamic{1}, dynamic{2}, false},
		{"map to field", mergo.Map, &field{1}, map[string]any{"value": 2}, false},
		{"map to interface", mergo.Map, &dynamic{1}, map[string]any{"value": 2}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := []func(*mergo.Config){mergo.WithTransformers(issue303FailInt{want})}
			if tc.deepCopy {
				opts = append(opts, mergo.WithSliceDeepCopy)
			}
			if err := tc.fn(tc.dst, tc.src, opts...); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
		})
	}
}

func TestIssue303MapInterfaces(t *testing.T) {
	type record struct{ Value any }
	dst := record{map[string]int{"a": 1}}
	if err := mergo.Map(&dst, map[string]any{"value": map[string]int{"a": 9, "b": 2}}); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"a": 1, "b": 2}
	if !reflect.DeepEqual(dst.Value, want) {
		t.Fatalf("got %#v, want %#v", dst.Value, want)
	}
	err := mergo.Map(&dst, map[string]any{"value": "wrong"})
	if !errors.Is(err, mergo.ErrDifferentArgumentsTypes) || !reflect.DeepEqual(dst.Value, want) {
		t.Fatalf("value=%#v err=%v", dst.Value, err)
	}
}

func TestIssue303MapCycle(t *testing.T) {
	type node struct {
		Next  *node
		Value int
	}
	dst := &node{}
	dst.Next = dst
	src := map[string]any{"value": 7}
	src["next"] = src
	if err := mergo.Map(dst, src); err != nil {
		t.Fatal(err)
	}
	if dst.Next != dst || dst.Value != 7 {
		t.Fatalf("cycle preserved=%t value=%d", dst.Next == dst, dst.Value)
	}
}

func TestIssue303MapValidation(t *testing.T) {
	var n int
	if err := mergo.Map(&n, map[string]any{}); !errors.Is(err, mergo.ErrNotSupported) {
		t.Fatalf("primitive destination: %v", err)
	}
	dst := []int{1}
	err := mergo.Map(&dst, []string{"x"}, mergo.WithAppendSlice)
	if err == nil || !strings.Contains(err.Error(), "cannot append") || !reflect.DeepEqual(dst, []int{1}) {
		t.Fatalf("dst=%v err=%v", dst, err)
	}
}

func TestIssue303MapSliceDeepCopy(t *testing.T) {
	type item struct{ Value int }
	first, last := &item{1}, &item{3}
	dst := map[string][]*item{"x": {first, last}}
	src := map[string][]*item{"x": {{2}}}
	if err := mergo.Merge(&dst, src, mergo.WithSliceDeepCopy); err != nil {
		t.Fatal(err)
	}
	got := dst["x"]
	if len(got) != 2 || got[0] != first || first.Value != 2 || got[1] != last || last.Value != 3 {
		t.Fatalf("unexpected in-place merge: %#v, first=%v last=%v", got, first, last)
	}
}

func TestIssue303NilSliceElement(t *testing.T) {
	dst := []any{1}
	if err := mergo.Merge(&dst, []any{nil}, mergo.WithSliceDeepCopy); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dst, []any{1}) {
		t.Fatalf("got %#v", dst)
	}
}

func TestIssue303MapKeys(t *testing.T) {
	// NaN cannot be looked up even with the key returned by MapKeys.
	dst := map[float64]int{}
	if err := mergo.Merge(&dst, map[float64]int{math.NaN(): 1, 2: 3}); err != nil {
		t.Fatal(err)
	}
	if len(dst) != 1 || dst[2] != 3 {
		t.Fatalf("got %v", dst)
	}
}

func TestIssue303PrivateMap(t *testing.T) {
	type record struct {
		Public  int
		private map[string]int
	}
	for _, m := range []map[string]int{nil, {"x": 1}} {
		dst := record{private: m}
		src := record{Public: 1, private: map[string]int{"x": 2, "y": 3}}
		if err := mergo.Merge(&dst, src, mergo.WithOverride); err != nil {
			t.Fatal(err)
		}
		if dst.Public != 1 || (m == nil && dst.private != nil) || (m != nil && !reflect.DeepEqual(dst.private, map[string]int{"x": 1})) {
			t.Fatalf("got %#v", dst)
		}
	}
}

func TestIssue303NilNestedMap(t *testing.T) {
	dst := map[string]map[string]int{"x": nil}
	src := map[string]map[string]int{"x": {"a": 1}}
	if err := mergo.Merge(&dst, src); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dst, src) {
		t.Fatalf("got %v want %v", dst, src)
	}
}

type issue303ResetMap struct{ dst *map[string]struct{} }

func (r issue303ResetMap) Transformer(typ reflect.Type) func(reflect.Value, reflect.Value) error {
	if typ != reflect.TypeOf(struct{}{}) {
		return nil
	}
	return func(reflect.Value, reflect.Value) error {
		// Reset the map after the initial nil check, while merging its value.
		*r.dst = nil
		return nil
	}
}

func TestIssue303MapResetDuringMerge(t *testing.T) {
	dst := map[string]struct{}{"x": {}, "old": {}}
	src := map[string]struct{}{"x": {}}
	if err := mergo.Merge(&dst, src, mergo.WithOverride, mergo.WithTransformers(issue303ResetMap{&dst})); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dst, src) {
		t.Fatalf("got %v, want %v", dst, src)
	}
}
