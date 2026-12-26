package mergo_test

import (
	"math"
	"reflect"
	"testing"

	"dario.cat/mergo"
)

func TestMergeAddressCycleBeyondInlineVisits(t *testing.T) {
	type node struct {
		Value int
		Next  *node
	}
	var dst, src node
	d, s := &dst, &src
	for i := 0; i < 12; i++ {
		d.Next, s.Next = new(node), new(node)
		d, s = d.Next, s.Next
	}
	d.Next, s.Next = d, s
	s.Value = 42
	if err := mergo.Merge(&dst, src); err != nil {
		t.Fatal(err)
	}
	if d.Next != d || d.Value != 42 {
		t.Fatalf("tail value %d, self-reference preserved %t", d.Value, d.Next == d)
	}
}

func TestMergeMapPairViews(t *testing.T) {
	type plain map[string][]int
	type named map[string][]int
	type views struct {
		A     plain
		B     named
		Again plain
	}
	d, s := plain{"items": {1}}, plain{"items": {2}}
	dst, src := views{d, named(d), d}, views{s, named(s), s}
	if err := mergo.Merge(&dst, src, mergo.WithAppendSlice); err != nil {
		t.Fatal(err)
	}
	if got := d["items"]; !reflect.DeepEqual(got, []int{1, 2, 2}) {
		t.Fatalf("got %v, want one append per distinct typed pair", got)
	}
}

func TestMergeMapPairTypeIdentity(t *testing.T) {
	type named map[string][]int
	for _, changeSrc := range []bool{false, true} {
		d, s := map[string][]int{"items": {1}}, map[string][]int{"items": {2}}
		dst, src := map[string]any{"first": d, "alias": d}, map[string]any{"first": s, "alias": s}
		if changeSrc {
			src["alias"] = named(s)
		} else {
			dst["alias"] = named(d)
		}
		if err := mergo.Merge(&dst, src, mergo.WithAppendSlice); err != nil {
			t.Fatal(err)
		}
		if got := d["items"]; !reflect.DeepEqual(got, []int{1, 2, 2}) {
			t.Fatalf("changeSrc=%t: got %v, want one append per typed pair", changeSrc, got)
		}
	}
}

func TestMergeSharedPairsAfterOverflow(t *testing.T) {
	type node map[string]any
	dst, src := node{}, node{}
	d, s := dst, src
	for i := 0; i < 32; i++ {
		nextD, nextS := node{}, node{}
		d["next"], s["next"] = nextD, nextS
		d, s = nextD, nextS
	}
	left, right := map[string][]int{"items": {1}}, map[string][]int{"items": {2}}
	d["a"], d["b"] = left, left
	s["a"], s["b"] = right, right
	if err := mergo.Merge(&dst, src, mergo.WithAppendSlice); err != nil {
		t.Fatal(err)
	}
	if got := left["items"]; !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("shared map pair after overflow: got %v, want [1 2]", got)
	}
}

func BenchmarkMergeFlatMap(b *testing.B) {
	dst, src := map[string]int{"x": 1, "y": 2}, map[string]int{"x": 3, "y": 4}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := mergo.Merge(&dst, src); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMergeNestedMap(b *testing.B) {
	dst, src := map[string]map[string]int{"x": {"y": 2}}, map[string]map[string]int{"x": {"y": 4}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := mergo.Merge(&dst, src); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMergeSingleNonReflexiveKey(t *testing.T) {
	for _, key := range []any{math.NaN(), [1]float64{math.NaN()}, complex(math.NaN(), 0)} {
		dst := map[any]int{}
		if err := mergo.Merge(&dst, map[any]int{key: 1}); err != nil {
			t.Fatal(err)
		}
		if len(dst) != 0 {
			t.Fatalf("copied non-reflexive key %v", key)
		}
	}
	dst := map[float64]int{}
	if err := mergo.Merge(&dst, map[float64]int{2: 3}); err != nil || dst[2] != 3 {
		t.Fatalf("got %v, %v", dst, err)
	}
}

func BenchmarkMergeSiblingMaps(b *testing.B) {
	b.Run("20", func(b *testing.B) { benchmarkSiblingMaps(b, 20) })
	b.Run("128", func(b *testing.B) { benchmarkSiblingMaps(b, 128) })
}

func benchmarkSiblingMaps(b *testing.B, n int) {
	dst, src := map[int]map[int]int{}, map[int]map[int]int{}
	for j := 0; j < n; j++ {
		dst[j] = map[int]int{1: 2}
		src[j] = map[int]int{1: 3}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := mergo.Merge(&dst, src); err != nil {
			b.Fatal(err)
		}
	}
}
