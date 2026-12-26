package mergo_test

import (
	"reflect"
	"testing"

	"dario.cat/mergo"
)

func TestIssue327MapSliceOverride(t *testing.T) {
	for _, tc := range []struct {
		name      string
		src, want []int
		opts      []func(*mergo.Config)
	}{
		{"override", []int{}, []int{1}, []func(*mergo.Config){mergo.WithOverride}},
		{"nonempty", []int{2}, []int{2}, []func(*mergo.Config){mergo.WithOverride}},
		{"direct nil", nil, nil, []func(*mergo.Config){mergo.WithOverride}},
		{"explicit empty slice", []int{}, []int{}, []func(*mergo.Config){mergo.WithOverride, mergo.WithOverrideEmptySlice}},
		{"all empty values", []int{}, []int{}, []func(*mergo.Config){mergo.WithOverwriteWithEmptyValue}},
		{"append", []int{}, []int{1}, []func(*mergo.Config){mergo.WithOverride, mergo.WithAppendSlice}},
		{"element merge", []int{}, []int{1}, []func(*mergo.Config){mergo.WithSliceDeepCopy}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := map[string][]int{"s": {1}}
			if err := mergo.Merge(&dst, map[string][]int{"s": tc.src}, tc.opts...); err != nil {
				t.Fatal(err)
			}
			if got, ok := dst["s"]; !ok || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want key s with %#v", dst, tc.want)
			}
		})
	}
}

func TestIssue327InterfaceMap(t *testing.T) {
	dst := map[string]any{"empty": []int{1}, "typedNil": []int{2}, "nil": []int{3}, "scalar": false}
	src := map[string]any{"empty": []int{}, "typedNil": []int(nil), "nil": nil, "scalar": []int{}, "new": []int{}}
	if err := mergo.Merge(&dst, src, mergo.WithOverride); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"empty": []int{1}, "typedNil": []int{2}, "nil": nil, "scalar": []int{}, "new": []int{}}
	if !reflect.DeepEqual(dst, want) {
		t.Fatalf("got %#v, want %#v", dst, want)
	}
}

func TestIssue327TypeCheck(t *testing.T) {
	for _, original := range [][]int{{}, {1}} {
		dst := map[string]any{"s": original}
		src := map[string]any{"s": []string{}}
		if err := mergo.Merge(&dst, src, mergo.WithOverride, mergo.WithTypeCheck); err == nil || !reflect.DeepEqual(dst["s"], original) {
			t.Fatalf("expected type error and unchanged %#v, got %#v and %v", original, dst, err)
		}
	}
}

func TestIssue327WithoutDereference(t *testing.T) {
	for _, original := range []any{false, 0, ""} {
		dst := map[string]any{"s": original}
		if err := mergo.Merge(&dst, map[string]any{"s": []int{1}}, mergo.WithoutDereference); err != nil {
			t.Fatal(err)
		}
		if dst["s"] != original {
			t.Fatalf("got %#v, want %#v", dst["s"], original)
		}
	}
}
