package mergo_test

import (
	"reflect"
	"testing"

	"dario.cat/mergo"
)

// A nil slice stored in an interface is distinct from a nil map element.
// Keep the existing map nil handling independent of transformer precedence.
func TestMapSliceTransformerNilValues(t *testing.T) {
	for _, tc := range []struct {
		name     string
		dst, src any
		override bool
		want     any
		calls    int
	}{
		{"nil source, typed", map[string][]int{"k": {1}}, map[string][]int{"k": nil}, false, []int{1}, 0},
		{"nil source, typed override", map[string][]int{"k": {1}}, map[string][]int{"k": nil}, true, []int(nil), 0},
		{"nil interface", map[string]any{"k": []int{1}}, map[string]any{"k": nil}, true, nil, 0},
		{"typed nil in interface", map[string]any{"k": []int{1}}, map[string]any{"k": []int(nil)}, false, []int{9}, 1},
		{"typed nil in interface override", map[string]any{"k": []int{1}}, map[string]any{"k": []int(nil)}, true, []int{9}, 1},
		{"nil destination interface", map[string]any{"k": nil}, map[string]any{"k": []int{2}}, false, []int{2}, 0},
		{"typed nil destination in interface", map[string]any{"k": []int(nil)}, map[string]any{"k": []int{2}}, true, []int{2}, 0},
		{"allocated empty destination", map[string][]int{"k": {}}, map[string][]int{"k": {2}}, false, []int{9}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			tf := &transformer{m: map[reflect.Type]func(reflect.Value, reflect.Value) error{
				reflect.TypeOf([]int{}): func(dst, src reflect.Value) error {
					calls++
					if dst.IsNil() {
						t.Fatal("unexpected nil destination")
					}
					dst.Set(reflect.ValueOf([]int{9}))
					return nil
				},
			}}
			opts := []func(*mergo.Config){mergo.WithTransformers(tf)}
			if tc.override {
				opts = append(opts, mergo.WithOverride)
			}
			dst := reflect.New(reflect.TypeOf(tc.dst))
			dst.Elem().Set(reflect.ValueOf(tc.dst))
			if err := mergo.Merge(dst.Interface(), tc.src, opts...); err != nil {
				t.Fatal(err)
			}
			value := dst.Elem().MapIndex(reflect.ValueOf("k"))
			if !value.IsValid() {
				t.Fatal("key was removed")
			}
			if got := value.Interface(); calls != tc.calls || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v (%d calls), want %#v (%d calls)", got, calls, tc.want, tc.calls)
			}
		})
	}
}

func TestMapSliceTransformerPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []func(*mergo.Config)
	}{
		{"default", nil},
		{"override", []func(*mergo.Config){mergo.WithOverride}},
		{"append", []func(*mergo.Config){mergo.WithAppendSlice}},
		{"deep copy", []func(*mergo.Config){mergo.WithSliceDeepCopy}},
		{"append and deep copy", []func(*mergo.Config){mergo.WithAppendSlice, mergo.WithSliceDeepCopy}},
		{"type check", []func(*mergo.Config){mergo.WithOverride, mergo.WithTypeCheck}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			tf := &transformer{m: map[reflect.Type]func(reflect.Value, reflect.Value) error{
				reflect.TypeOf([]int{}): func(dst, src reflect.Value) error {
					calls++
					if !dst.CanSet() || !reflect.DeepEqual(dst.Interface(), []int{1}) || !reflect.DeepEqual(src.Interface(), []int{2}) {
						t.Fatalf("unexpected transformer inputs: dst=%v src=%v", dst, src)
					}
					dst.Set(reflect.ValueOf([]int{9}))
					return nil
				},
			}}
			opts := append(tc.opts, mergo.WithTransformers(tf))
			dst := map[string][]int{"k": {1}}
			src := map[string][]int{"k": {2}}
			if err := mergo.Merge(&dst, src, opts...); err != nil {
				t.Fatal(err)
			}
			if calls != 1 || !reflect.DeepEqual(dst["k"], []int{9}) {
				t.Fatalf("got %v after %d calls, want [9] after one call", dst, calls)
			}
		})
	}
}
