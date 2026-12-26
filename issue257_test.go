package mergo_test

import (
	"errors"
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

func TestIssue257TransformerPrecedence(t *testing.T) {
	rejection := errors.New("rejected by transformer")
	for _, tc := range []struct {
		name  string
		value any
		opt   func(*mergo.Config)
		err   error
	}{
		{"nonassignable", 1, mergo.WithOverride, nil},
		{"assignable", "one", mergo.WithAppendSlice, nil},
		{"reject", 1, mergo.WithAppendSlice, rejection},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dst := struct{ Values []string }{[]string{}}
			raw := []any{tc.value}
			calls := 0
			tf := &transformer{m: map[reflect.Type]func(reflect.Value, reflect.Value) error{
				reflect.TypeOf(dst.Values): func(d, s reflect.Value) error {
					calls++
					if !reflect.DeepEqual(s.Interface(), raw) {
						t.Fatalf("expected original []any, got %T", s.Interface())
					}
					if tc.err != nil {
						return tc.err
					}
					d.Set(reflect.ValueOf([]string{"handled"}))
					return nil
				},
			}}
			err := mergo.Map(&dst, map[string]any{"values": raw}, tc.opt, mergo.WithTransformers(tf))
			if calls != 1 || !errors.Is(err, tc.err) {
				t.Fatalf("calls=%d, error=%v", calls, err)
			}
			if tc.err == nil && !reflect.DeepEqual(dst.Values, []string{"handled"}) {
				t.Fatalf("unexpected result %v", dst)
			}
		})
	}
}

func TestIssue257AppendBeforeDeepCopy(t *testing.T) {
	dst := struct{ Values []string }{[]string{"old"}}
	err := mergo.Map(&dst, map[string]any{"values": []any{"new"}}, mergo.WithSliceDeepCopy, mergo.WithAppendSlice, mergo.WithTransformers(&transformer{}))
	if err != nil || !reflect.DeepEqual(dst.Values, []string{"old", "new"}) {
		t.Fatalf("got %v, error %v", dst, err)
	}
}

func FuzzMapSliceDeepCopyOverlap(f *testing.F) {
	f.Add(byte(1), byte(1))
	f.Add(byte(0), byte(3))
	f.Fuzz(func(t *testing.T, n, extra byte) {
		size := int(n % 16)
		dst := struct{ Values []map[string]int }{make([]map[string]int, size)}
		src := make([]any, size+1+int(extra%16))
		for i := range dst.Values {
			dst.Values[i] = map[string]int{}
			src[i] = map[string]int{"x": i + 1}
		}
		for i := size; i < len(src); i++ {
			src[i] = i
		}
		if err := mergo.Map(&dst, map[string]any{"values": src}, mergo.WithSliceDeepCopy); err != nil {
			t.Fatal(err)
		}
		if len(dst.Values) != size {
			t.Fatal("destination grew")
		}
		for i, m := range dst.Values {
			if m["x"] != i+1 {
				t.Fatalf("index %d was not merged", i)
			}
		}
	})
}

func FuzzMapSliceTransformerSource(f *testing.F) {
	f.Add("one", false)
	f.Add("", true)
	f.Fuzz(func(t *testing.T, value string, appendMode bool) {
		dst := struct{ Values []string }{[]string{}}
		raw := []any{value, len(value)}
		calls := 0
		tf := &transformer{m: map[reflect.Type]func(reflect.Value, reflect.Value) error{
			reflect.TypeOf(dst.Values): func(d, s reflect.Value) error {
				calls++
				if !reflect.DeepEqual(s.Interface(), raw) {
					t.Fatal("source changed before dispatch")
				}
				d.Set(reflect.ValueOf([]string{value}))
				return nil
			},
		}}
		opts := []func(*mergo.Config){mergo.WithTransformers(tf)}
		if appendMode {
			opts = append(opts, mergo.WithAppendSlice)
		}
		err := mergo.Map(&dst, map[string]any{"values": raw}, opts...)
		if err != nil || calls != 1 || !reflect.DeepEqual(dst.Values, []string{value}) {
			t.Fatalf("calls=%d, error=%v", calls, err)
		}
	})
}
