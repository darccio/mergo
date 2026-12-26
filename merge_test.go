package mergo_test

import (
	"reflect"
	"testing"

	"dario.cat/mergo"
)

type transformer struct {
	m map[reflect.Type]func(dst, src reflect.Value) error
}

func (s *transformer) Transformer(t reflect.Type) func(dst, src reflect.Value) error {
	if fn, ok := s.m[t]; ok {
		return fn
	}
	return nil
}

type foo struct {
	Bar *bar
	s   string
}

type bar struct {
	s map[string]string
	i int
}

func TestMergeWithTransformerNilStruct(t *testing.T) {
	a := foo{s: "foo"}
	b := foo{Bar: &bar{i: 2, s: map[string]string{"foo": "bar"}}}

	if err := mergo.Merge(&a, &b, mergo.WithOverride, mergo.WithTransformers(&transformer{
		m: map[reflect.Type]func(dst, src reflect.Value) error{
			reflect.TypeOf(&bar{}): func(dst, src reflect.Value) error {
				// Do sthg with Elem
				t.Log(dst.Elem().FieldByName("i"))
				t.Log(src.Elem())
				return nil
			},
		},
	})); err != nil {
		t.Error(err)
	}

	if a.s != "foo" {
		t.Errorf("b not merged in properly: a.s.Value(%s) != expected(%s)", a.s, "foo")
	}

	if a.Bar == nil {
		t.Errorf("b not merged in properly: a.Bar shouldn't be nil")
	}
}

func TestMergeNonPointer(t *testing.T) {
	dst := bar{
		i: 1,
	}
	src := bar{
		i: 2,
		s: map[string]string{
			"a": "1",
		},
	}
	want := mergo.ErrNonPointerArgument

	if got := mergo.Merge(dst, src); got != want {
		t.Errorf("want: %s, got: %s", want, got)
	}
}

func TestMapUnsupportedMapType(t *testing.T) {
	t.Run("dst is not map[string]interface{}", func(t *testing.T) {
		dst := make(map[string]int)
		if err := mergo.Map(&dst, simpleTest{Value: 42}); err != mergo.ErrExpectedMapAsDestination {
			t.Errorf("got %v, want %v", err, mergo.ErrExpectedMapAsDestination)
		}
	})
	t.Run("src is not map[string]interface{}", func(t *testing.T) {
		dst := simpleTest{}
		if err := mergo.Map(&dst, map[string]int{"value": 42}); err != mergo.ErrNotSupported {
			t.Errorf("got %v, want %v", err, mergo.ErrNotSupported)
		}
	})
}

func TestMapNonPointer(t *testing.T) {
	dst := make(map[string]bar)
	src := map[string]bar{
		"a": {
			i: 2,
			s: map[string]string{
				"a": "1",
			},
		},
	}
	want := mergo.ErrNonPointerArgument
	if got := mergo.Merge(dst, src); got != want {
		t.Errorf("want: %s, got: %s", want, got)
	}
}

func TestMergeMapSliceValuesOverrideSemantics(t *testing.T) {
	testCases := []struct {
		name    string
		dst     map[string]interface{}
		src     map[string]interface{}
		want    map[string]interface{}
		options []func(*mergo.Config)
	}{
		{
			name: "override: empty src slice must not wipe non-empty dst slice",
			dst:  map[string]interface{}{"s": []int{1, 2}},
			src:  map[string]interface{}{"s": []int{}},
			want: map[string]interface{}{"s": []int{1, 2}},
			options: []func(*mergo.Config){
				mergo.WithOverride,
			},
		},
		{
			name: "override + WithOverrideEmptySlice: empty src slice overrides",
			dst:  map[string]interface{}{"s": []int{1, 2}},
			src:  map[string]interface{}{"s": []int{}},
			want: map[string]interface{}{"s": []int{}},
			options: []func(*mergo.Config){
				mergo.WithOverride,
				mergo.WithOverrideEmptySlice,
			},
		},
		{
			name: "no override: empty dst slice is filled from non-empty src slice",
			dst:  map[string]interface{}{"s": []int{}},
			src:  map[string]interface{}{"s": []int{1, 2}},
			want: map[string]interface{}{"s": []int{1, 2}},
		},
		{
			name: "no override: non-empty dst slice is kept",
			dst:  map[string]interface{}{"s": []int{1}},
			src:  map[string]interface{}{"s": []int{2}},
			want: map[string]interface{}{"s": []int{1}},
		},
		{
			name: "override: non-empty src slice replaces non-empty dst slice",
			dst:  map[string]interface{}{"s": []int{1}},
			src:  map[string]interface{}{"s": []int{2}},
			want: map[string]interface{}{"s": []int{2}},
			options: []func(*mergo.Config){
				mergo.WithOverride,
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dst := map[string]interface{}{}
			for k, v := range tc.dst {
				dst[k] = v
			}
			if err := mergo.Merge(&dst, tc.src, tc.options...); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(dst, tc.want) {
				t.Errorf("want %#v, got %#v", tc.want, dst)
			}
		})
	}
}

func TestMergeStructSliceEmptySrcDoesNotOverride(t *testing.T) {
	type withSlice struct {
		S []int
	}
	// Control case: the struct-field slice path already keeps non-empty dst
	// slices when the src slice is empty, even with WithOverride.
	dst := withSlice{S: []int{1, 2}}
	src := withSlice{S: []int{}}
	if err := mergo.Merge(&dst, src, mergo.WithOverride); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(dst.S, []int{1, 2}) {
		t.Errorf("want [1 2], got %#v", dst.S)
	}
}
