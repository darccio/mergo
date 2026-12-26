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
	t.Run("pointerField", func(t *testing.T) {
		dst := struct{ Value *int }{&value}
		if err := mergo.Map(&dst, map[string]any{"value": (*int)(nil)}); err != nil || dst.Value != nil {
			t.Fatalf("dst=%v err=%v", dst, err)
		}
	})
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

func TestMergeSharedMapPairs(t *testing.T) {
	for _, tc := range []struct {
		name  string
		merge func(any, any, ...func(*mergo.Config)) error
	}{
		{"Merge", mergo.Merge},
		{"Map", mergo.Map},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type child map[string][]int
			dstChild := child{"items": {1}}
			srcChild := child{"items": {2}}
			otherDst := child{"items": {3}}
			dst := map[string]child{
				"first":    dstChild,
				"alias":    dstChild,
				"extra":    dstChild,
				"distinct": otherDst,
			}
			src := map[string]child{
				"first":    srcChild,
				"alias":    srcChild,
				"extra":    {"extra": {4}},
				"distinct": srcChild,
			}

			if err := tc.merge(&dst, src, mergo.WithAppendSlice); err != nil {
				t.Fatal(err)
			}
			if items := dstChild["items"]; len(items) != 2 || items[0] != 1 || items[1] != 2 {
				t.Fatalf("shared pair: got %v, want [1 2]", items)
			}
			if items := dstChild["extra"]; len(items) != 1 || items[0] != 4 {
				t.Fatalf("distinct source: got %v, want [4]", items)
			}
			if items := otherDst["items"]; len(items) != 2 || items[0] != 3 || items[1] != 2 {
				t.Fatalf("distinct destination: got %v, want [3 2]", items)
			}
		})
	}
}

func TestMergePrivateMapBeforeExportedAlias(t *testing.T) {
	type record struct {
		private map[string]int
		Public  map[string]int
	}
	a, b := map[string]int{}, map[string]int{"x": 1}
	dst := record{private: a, Public: a}
	src := record{private: b, Public: b}
	if err := mergo.Merge(&dst, src); err != nil {
		t.Fatal(err)
	}
	if dst.Public["x"] != 1 {
		t.Fatalf("exported alias was skipped: got %v", dst.Public)
	}
}

func TestSelfReferentialMaps(t *testing.T) {
	for _, tc := range []struct {
		name  string
		merge func(any, any, ...func(*mergo.Config)) error
	}{
		{"Merge", mergo.Merge},
		{"Map", mergo.Map},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := map[string]any{"keep": 1}
			src := map[string]any{"add": 2}
			dst["self"], src["self"] = dst, src
			if err := tc.merge(&dst, src); err != nil {
				t.Fatal(err)
			}
			self, ok := dst["self"].(map[string]any)
			if !ok || self["keep"] != 1 || self["add"] != 2 {
				t.Fatal("self-reference lost existing or merged entries")
			}
			dst["after"] = 3
			if self["after"] != 3 {
				t.Fatal("self-reference no longer points to the destination")
			}
		})
	}
}

func TestDeepMapCycle(t *testing.T) {
	type node map[string]node
	dst, src := node{}, node{}
	d, s := dst, src
	// Exercise cycle detection beyond the inline visit buffer.
	for i := 0; i < 10; i++ {
		d["next"], s["next"] = node{}, node{}
		d, s = d["next"], s["next"]
	}
	d["self"], s["self"] = d, s
	s["new"] = node{}
	if err := mergo.Merge(&dst, src); err != nil {
		t.Fatal(err)
	}
	if _, ok := d["new"]; !ok {
		t.Fatal("missing entry at the cycle")
	}
}
