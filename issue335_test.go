package mergo_test

import (
	"reflect"
	"testing"

	"dario.cat/mergo"
)

// These are the map-to-struct semantics of v1.0.2. In particular, a
// typed nil clears a pointer even when WithOverride is absent.
func TestIssue335MapCompatibility(t *testing.T) {
	type child struct{ N int }
	type record struct {
		Labels        map[string]int
		Pointer       *int
		Items         []int
		Number        int
		Typed, Mapped child
	}
	type option = func(*mergo.Config)
	for _, tc := range []struct {
		name     string
		fn       func(any, any, ...option) error
		opts     []option
		override bool
	}{
		{"default", mergo.Map, nil, false},
		{"override", mergo.Map, []option{mergo.WithOverride}, true},
		{"legacy", mergo.MapWithOverwrite, nil, true},
		{"empty", mergo.Map, []option{mergo.WithOverwriteWithEmptyValue}, true},
	} {
		for _, preserve := range []bool{false, true} {
			name := tc.name
			if preserve {
				name += "/preserve"
			}
			t.Run(name, func(t *testing.T) {
				n := 42
				dst := record{map[string]int{"keep": 1, "old": 1}, &n, []int{1}, n, child{n}, child{n}}
				src := map[string]any{
					"labels":  map[string]int{"old": 2, "new": 3},
					"pointer": (*int)(nil), "items": []int{}, "number": 0,
					"typed": child{}, "mapped": map[string]any{"n": 0},
				}
				opts := tc.opts
				if preserve {
					opts = append(opts, mergo.WithPreserveMissingMapKeys)
				}
				if err := tc.fn(&dst, src, opts...); err != nil {
					t.Fatal(err)
				}
				want := record{map[string]int{"old": 1, "new": 3}, nil, []int{1}, n, child{n}, child{n}}
				if preserve {
					want.Labels["keep"] = 1
				}
				if tc.override {
					want.Labels["old"] = 2
					want.Items = []int{}
					want.Number, want.Typed.N, want.Mapped.N = 0, 0, 0
				}
				if !reflect.DeepEqual(dst, want) {
					t.Fatalf("got %#v, want %#v", dst, want)
				}
			})
		}
	}
}

func TestIssue335PreserveNestedKeys(t *testing.T) {
	type labels map[string]map[string]int
	preserve, empty := mergo.WithPreserveMissingMapKeys, mergo.WithOverwriteWithEmptyValue
	for _, opts := range [][]func(*mergo.Config){{preserve, empty}, {empty, preserve}} {
		for _, src := range []labels{nil, {}, {"x": nil}, {"x": {}}, {"x": {"count": 0}}} {
			dst := labels{"keep": {"a": 1}, "x": {"keep": 2, "count": 3}}
			if err := mergo.Merge(&dst, src, opts...); err != nil {
				t.Fatal(err)
			}
			want := labels{"keep": {"a": 1}, "x": {"keep": 2, "count": 3}}
			// A present nil entry still replaces the entire value.
			if inner, ok := src["x"]; ok {
				if inner == nil {
					want["x"] = nil
				} else if _, ok := inner["count"]; ok {
					want["x"]["count"] = 0
				}
			}
			if !reflect.DeepEqual(dst, want) {
				t.Fatalf("src %#v: got %#v, want %#v", src, dst, want)
			}
		}
	}
}
