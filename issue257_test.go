package mergo_test

import (
	"reflect"
	"strings"
	"testing"

	"dario.cat/mergo"
)

func TestIssue257MapSlice(t *testing.T) {
	type record struct{ Values []string }
	type option = func(*mergo.Config)
	for _, tc := range []struct {
		name string
		dst  []string
		src  []any
		opts []option
		want []string
	}{
		{"fill", nil, []any{"a"}, nil, []string{"a"}},
		{"keep", []string{"a"}, []any{1}, nil, []string{"a"}},
		{"replace", []string{"a"}, []any{"b"}, []option{mergo.WithOverride}, []string{"b"}},
		{"append", []string{"a"}, []any{"b"}, []option{mergo.WithAppendSlice}, []string{"a", "b"}},
		{"empty", []string{"a"}, []any{}, []option{mergo.WithOverride}, []string{}},
		{"nil", []string{"a"}, nil, []option{mergo.WithOverride}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := record{tc.dst}
			if err := mergo.Map(&dst, map[string]any{"values": tc.src}, tc.opts...); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(dst.Values, tc.want) {
				t.Fatalf("got %#v, want %#v", dst.Values, tc.want)
			}
		})
	}
}

func TestIssue257MapSliceInvalidElement(t *testing.T) {
	for _, opt := range []func(*mergo.Config){mergo.WithOverride, mergo.WithAppendSlice} {
		for _, bad := range []any{nil, 1, "2", float64(2)} {
			backing := []int64{7, 8, 9}
			dst := struct{ Values []int64 }{backing[:1]}
			err := mergo.Map(&dst, map[string]any{"values": []any{int64(1), bad}}, opt)
			if err == nil || !strings.Contains(err.Error(), "Values") || !strings.Contains(err.Error(), "element 1") {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(dst.Values) != 1 || &dst.Values[0] != &backing[0] || !reflect.DeepEqual(backing, []int64{7, 8, 9}) {
				t.Fatal("failed mapping modified the destination slice")
			}
		}
	}
}

func TestIssue257MapNullableElements(t *testing.T) {
	n := 1
	var dst struct{ Values []*int }
	src := map[string]any{"values": []any{nil, (*int)(nil), &n}}
	if err := mergo.Map(&dst, src); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(dst.Values, []*int{nil, nil, &n}) {
		t.Fatalf("got %v", dst.Values)
	}
}
