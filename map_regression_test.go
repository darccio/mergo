package mergo_test

import (
	"testing"

	"dario.cat/mergo"
)

func TestRegressionMapTypes(t *testing.T) {
	type alias = map[string]any
	type defined map[string]any
	type record struct{ Value int }
	for _, tc := range []struct {
		name     string
		src, dst any
	}{
		{"typed", map[string]int{"value": 42}, &map[string]int{}},
		{"integerKeys", map[int]any{1: 42}, &map[int]any{}},
		{"defined", defined{"value": 42}, &defined{}},
	} {
		t.Run(tc.name+"/source", func(t *testing.T) {
			if err := mergo.Map(&record{}, tc.src); err != mergo.ErrNotSupported {
				t.Fatalf("got %v, want ErrNotSupported", err)
			}
		})
		t.Run(tc.name+"/destination", func(t *testing.T) {
			if err := mergo.Map(tc.dst, record{42}); err != mergo.ErrExpectedMapAsDestination {
				t.Fatalf("got %v, want ErrExpectedMapAsDestination", err)
			}
		})
	}
	t.Run("aliasRoundTrip", func(t *testing.T) {
		m := alias{}
		if err := mergo.Map(&m, record{42}); err != nil || m["value"] != 42 {
			t.Fatalf("map=%v err=%v", m, err)
		}
		var dst record
		if err := mergo.Map(&dst, m); err != nil || dst.Value != 42 {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
	t.Run("sameType", func(t *testing.T) {
		dst := map[string]int{"a": 1}
		if err := mergo.Map(&dst, map[string]int{"b": 2}); err != nil || dst["a"] != 1 || dst["b"] != 2 {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
	t.Run("invalidChild", func(t *testing.T) {
		var dst struct{ Child *record }
		err := mergo.Map(&dst, map[string]any{"child": map[string]int{"value": 42}})
		if err != mergo.ErrNotSupported || dst.Child != nil {
			t.Fatalf("child=%v err=%v", dst.Child, err)
		}
	})
	t.Run("incompatibleKeys", func(t *testing.T) {
		dst := map[string]int{}
		if err := mergo.Map(&dst, map[int]int{1: 42}); err != mergo.ErrDifferentArgumentsTypes {
			t.Fatalf("got %v, want ErrDifferentArgumentsTypes", err)
		}
	})
	t.Run("mapToScalarPointer", func(t *testing.T) {
		var dst struct{ Value *int }
		err := mergo.Map(&dst, map[string]any{"value": map[string]any{"x": 42}})
		if err != mergo.ErrExpectedStructAsDestination || dst.Value != nil {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
	t.Run("assignableKeys", func(t *testing.T) {
		dst := map[any]int{}
		if err := mergo.Map(&dst, map[string]int{"x": 42}); err != nil || dst["x"] != 42 {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
	t.Run("mapToScalar", func(t *testing.T) {
		dst := record{7}
		err := mergo.Map(&dst, map[string]any{"value": map[string]any{"x": 42}})
		if err == nil || dst.Value != 7 {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
}

func TestRegressionNilArguments(t *testing.T) {
	type record struct{ Value int }
	for _, tc := range []struct {
		name     string
		fn       func(any, any, ...func(*mergo.Config)) error
		dst, src any
	}{
		{"mergeDst", mergo.Merge, (*record)(nil), record{}},
		{"mergeSrc", mergo.Merge, &record{}, (*record)(nil)},
		{"mapDst", mergo.Map, (*record)(nil), map[string]any{}},
		{"mapSrc", mergo.Map, &record{}, (*map[string]any)(nil)},
		{"mapStructSrc", mergo.Map, &map[string]any{}, (*record)(nil)},
		{"mapPointerDst", mergo.Map, (*map[string]any)(nil), record{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fn(tc.dst, tc.src); err != mergo.ErrNilArguments {
				t.Fatalf("got %v, want ErrNilArguments", err)
			}
		})
	}
	t.Run("nilContainers", func(t *testing.T) {
		m := map[string]int{"a": 1}
		if err := mergo.Merge(&m, map[string]int(nil)); err != nil || m["a"] != 1 {
			t.Fatalf("map=%v err=%v", m, err)
		}
		s := []int{1}
		if err := mergo.Merge(&s, []int(nil)); err != nil || len(s) != 1 || s[0] != 1 {
			t.Fatalf("slice=%v err=%v", s, err)
		}
	})
}

func TestRegressionMapPointer(t *testing.T) {
	var empty any
	value := 73
	for _, opt := range []struct {
		name string
		opts []func(*mergo.Config)
		want int
	}{
		{"default", nil, 42},
		{"override", []func(*mergo.Config){mergo.WithOverride}, 73},
		{"overwriteEmpty", []func(*mergo.Config){mergo.WithOverwriteWithEmptyValue}, 73},
		{"withoutDereference", []func(*mergo.Config){mergo.WithoutDereference}, 42},
	} {
		for _, tc := range []struct {
			name string
			src  any
			want int
		}{
			{"nil", nil, 42}, {"typedNil", (*int)(nil), 42}, {"nilInterface", &empty, 42}, {"value", &value, opt.want},
		} {
			t.Run(opt.name+"/"+tc.name, func(t *testing.T) {
				dst := struct{ Value int }{42}
				err := mergo.Map(&dst, map[string]any{"value": tc.src}, opt.opts...)
				if err != nil || dst.Value != tc.want {
					t.Fatalf("value=%d want=%d err=%v", dst.Value, tc.want, err)
				}
			})
		}
	}
	t.Run("interfaceMap", func(t *testing.T) {
		var child any = map[string]any{"value": 42}
		var dst struct{ Child struct{ Value int } }
		if err := mergo.Map(&dst, map[string]any{"child": &child}); err != nil || dst.Child.Value != 42 {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
}

func TestRegressionMapEmptyValuePolicy(t *testing.T) {
	type record struct {
		Entries map[string]int
		Pointer *int
		Number  int
	}
	value := 42
	src := map[string]any{"child": map[string]any{
		"entries": map[string]int{},
		"pointer": (*int)(nil),
		"number":  0,
	}}
	for _, tc := range []struct {
		name    string
		mapFunc func(any, any, ...func(*mergo.Config)) error
		opts    []func(*mergo.Config)
		clear   bool
		number  int
	}{
		{"default", mergo.Map, nil, false, 42},
		{"override", mergo.Map, []func(*mergo.Config){mergo.WithOverride}, false, 0},
		{"legacyOverride", mergo.MapWithOverwrite, nil, false, 0},
		{"overwriteEmpty", mergo.Map, []func(*mergo.Config){mergo.WithOverwriteWithEmptyValue}, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := struct{ Child record }{record{map[string]int{"keep": 1}, &value, 42}}
			if err := tc.mapFunc(&dst, src, tc.opts...); err != nil {
				t.Fatal(err)
			}
			got := dst.Child
			if tc.clear {
				if len(got.Entries) != 0 || got.Pointer != nil {
					t.Errorf("expected entries and pointer to be cleared, got %+v", got)
				}
			} else if got.Entries["keep"] != 1 || got.Pointer != &value {
				t.Errorf("expected entries and pointer to be preserved, got %+v", got)
			}
			if got.Number != tc.number {
				t.Errorf("number = %d, want %d", got.Number, tc.number)
			}
		})
	}
}

func TestRegressionNilMapDestination(t *testing.T) {
	var dst map[string]any
	if err := mergo.Map(&dst, struct{}{}); err != nil || dst != nil {
		t.Fatalf("empty dst=%v err=%v", dst, err)
	}
	if err := mergo.Map(&dst, struct{ Value int }{42}); err != nil || dst["value"] != 42 {
		t.Fatalf("dst=%v err=%v", dst, err)
	}
}
