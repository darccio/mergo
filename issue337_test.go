package mergo_test

import (
	"errors"
	"reflect"
	"testing"

	"dario.cat/mergo"
)

func TestIssue337IncompatibleMapField(t *testing.T) {
	type record struct{ M map[string]int }
	for _, tc := range []struct {
		name string
		src  any
	}{
		{"integer", struct{ M int }{1}},
		{"slice", struct{ M []int }{[]int{1}}},
		{"interface", struct{ M any }{map[string]int{"x": 1}}},
	} {
		for _, state := range []string{"nil", "initialized"} {
			t.Run(tc.name+"/"+state, func(t *testing.T) {
				var dst, want record
				if state == "initialized" {
					dst.M = map[string]int{"keep": 1}
					want.M = map[string]int{"keep": 1}
				}
				err := mergo.Map(&dst, tc.src, mergo.WithOverride)
				if !errors.Is(err, mergo.ErrDifferentArgumentsTypes) {
					t.Fatalf("got %v, want %v", err, mergo.ErrDifferentArgumentsTypes)
				}
				if !reflect.DeepEqual(dst, want) {
					t.Fatalf("override changed destination: got %#v, want %#v", dst, want)
				}
				if err := mergo.Map(&dst, tc.src); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(dst, want) {
					t.Fatalf("default merge changed destination: got %#v, want %#v", dst, want)
				}
			})
		}
	}
}
