package mergo

import (
	"reflect"
	"testing"
)

func FuzzTypedSlice(f *testing.F) {
	f.Add([]byte{0, 2, 1}, true)
	f.Add([]byte{0, 0}, false)
	f.Add([]byte{}, true)
	f.Add([]byte{3, 4}, false)
	f.Fuzz(func(t *testing.T, b []byte, appendMode bool) {
		if len(b) > 128 {
			return
		}
		in := make([]any, len(b))
		valid := true
		want := []string{}
		if appendMode {
			want = append(want, "old")
		}
		for i, x := range b {
			switch x % 5 {
			case 0, 1:
				in[i] = string([]byte{x})
				want = append(want, in[i].(string))
			case 2:
				in[i] = nil
				valid = false
			case 3:
				in[i] = int(x)
				valid = false
			case 4:
				in[i] = (*string)(nil)
				valid = false
			}
		}
		dst := struct{ V []string }{[]string{"old"}}
		opt := WithOverride
		if appendMode {
			opt = WithAppendSlice
		}
		err := Map(&dst, map[string]any{"v": in}, opt)
		if !valid {
			want = []string{"old"}
		}
		if (err == nil) != valid || !reflect.DeepEqual(dst.V, want) {
			t.Fatalf("got %#v, err %v, want %#v, valid %t", dst.V, err, want, valid)
		}
	})
}

func FuzzNestedMaps(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3}, uint8(7))
	f.Add([]byte{}, uint8(127))
	f.Fuzz(func(t *testing.T, b []byte, flags uint8) {
		if len(b) > 128 {
			return
		}
		a := map[string]any{"keep": 1, "values": []int{2}, "n": 0}
		s := map[string]any{"values": []int{}, "n": len(b)}
		for i, x := range b {
			key := string([]byte{x})
			switch x % 4 {
			case 0:
				s[key] = nil
			case 1:
				s[key] = []int{i}
			case 2:
				s[key] = false
			case 3:
				s[key] = map[string]int{"x": i}
			}
		}
		dst := map[string]map[string]any{"m": a}
		src := map[string]map[string]any{"m": s}
		opts := []func(*Config){WithPreserveMissingMapKeys}
		for i, o := range []func(*Config){WithOverride, WithOverwriteWithEmptyValue, WithAppendSlice, WithTypeCheck, WithoutDereference, WithSliceDeepCopy, WithOverrideEmptySlice} {
			if flags&(1<<i) != 0 {
				opts = append(opts, o)
			}
		}
		if err := Merge(&dst, src, opts...); err != nil {
			t.Fatal(err)
		}
		if dst["m"]["keep"] != 1 {
			t.Fatalf("destination-only key lost with flags %08b", flags)
		}
	})
}

func FuzzCycles(f *testing.F) {
	f.Add(uint8(2), uint8(3), true)
	f.Add(uint8(4), uint8(6), false)
	f.Fuzz(func(t *testing.T, a, b uint8, ptr bool) {
		if ptr {
			var x any
			x = &x
			for i := 0; i < int(a%25); i++ {
				p := x
				x = &p
			}
			if isEmptyValue(reflect.ValueOf(x), true) {
				t.Fatal("empty cycle")
			}
			return
		}
		type node map[string]node
		ring := func(n uint8) node {
			root := node{}
			p := root
			for i := 0; i < int(n%16); i++ {
				p["next"] = node{}
				p = p["next"]
			}
			p["next"] = root
			return root
		}
		dst, src := ring(a), ring(b)
		src["add"] = node{}
		if err := Merge(&dst, src); err != nil {
			t.Fatal(err)
		}
		if dst["add"] == nil {
			t.Fatal("missing entry after merging rings")
		}
	})
}

// A nil slice stored directly in a typed map takes the nil-entry path.
// A non-nil interface containing a typed nil slice takes the slice path.
func FuzzMapEmpty110(f *testing.F) {
	f.Add([]byte{1}, []byte{}, uint8(0))
	f.Add([]byte{1}, []byte{}, uint8(1))
	f.Add([]byte{1}, []byte{}, uint8(2))
	f.Add([]byte{}, []byte{2}, uint8(28))
	f.Fuzz(func(t *testing.T, dest, source []byte, mask uint8) {
		if len(dest) > 128 || len(source) > 128 {
			return
		}
		a, b := append([]byte{}, dest...), append([]byte{}, source...)
		if mask&1 != 0 {
			b = nil
		}
		opts := []func(*Config){WithOverride}
		for i, opt := range []func(*Config){WithOverrideEmptySlice, WithOverwriteWithEmptyValue, WithTypeCheck, WithoutDereference} {
			if mask&(2<<i) != 0 {
				opts = append(opts, opt)
			}
		}
		want := b
		if len(a) > 0 && len(b) == 0 && mask&(2|4) == 0 {
			want = a
		}
		dynamic := map[string]any{"s": a}
		if err := Merge(&dynamic, map[string]any{"s": b}, opts...); err != nil || !reflect.DeepEqual(dynamic["s"], want) {
			t.Fatalf("dynamic: got %#v want %#v err %v", dynamic, want, err)
		}
		if b == nil {
			want = nil
		}
		typed := map[string][]byte{"s": a}
		if err := Merge(&typed, map[string][]byte{"s": b}, opts...); err != nil {
			t.Fatal(err)
		}
		if got, ok := typed["s"]; !ok || !reflect.DeepEqual(got, want) {
			t.Fatalf("typed: got %#v want %#v", typed, want)
		}
	})
}

// Each distinct child pair must append once, regardless of alias count,
// traversal order or whether it fits in the inline visit buffer.
func FuzzMapPairTracking(f *testing.F) {
	f.Add(uint8(0), uint8(0), false)
	f.Add(uint8(22), uint8(2), true)
	f.Add(uint8(23), uint8(1), false)
	f.Add(uint8(63), uint8(3), true)
	f.Fuzz(func(t *testing.T, width, repeats uint8, cycle bool) {
		type node map[int]any
		dst, src := node{}, node{}
		n := 1 + int(width%64)
		aliases := 2 + int(repeats%4)
		for i := 0; i < n; i++ {
			d, s := node{-1: []int{i}}, node{-1: []int{i + 1}}
			if cycle {
				d[-2], s[-2] = dst, src
			}
			for j := 0; j < aliases; j++ {
				dst[j*n+i], src[j*n+i] = d, s
			}
		}
		if err := Merge(&dst, src, WithAppendSlice); err != nil {
			t.Fatal(err)
		}
		if len(dst) != n*aliases {
			t.Fatalf("got %d entries, want %d", len(dst), n*aliases)
		}
		for k, raw := range dst {
			i := k % n
			child := raw.(node)
			if reflect.ValueOf(child).Pointer() != reflect.ValueOf(dst[i]).Pointer() {
				t.Fatalf("lost alias at %d", k)
			}
			if got := child[-1]; !reflect.DeepEqual(got, []int{i, i + 1}) {
				t.Fatalf("child %d: got %v, want one append", k, got)
			}
			if cycle && reflect.ValueOf(child[-2]).Pointer() != reflect.ValueOf(dst).Pointer() {
				t.Fatalf("lost back edge at %d", k)
			}
		}
	})
}

// Model option precedence independently for scalar fields and slice fields.
func FuzzMergeOptions(f *testing.F) {
	f.Add([]byte{1}, []byte{}, uint8(1))
	f.Add([]byte{1}, []byte{2}, uint8(31))
	f.Add([]byte{}, []byte{3}, uint8(0))
	f.Add([]byte{4}, []byte{}, uint8(8))
	f.Fuzz(func(t *testing.T, a, b []byte, mask uint8) {
		if len(a) > 128 || len(b) > 128 {
			return
		}
		type record struct {
			N      int
			Values []byte
		}
		dst := record{len(a), append([]byte{}, a...)}
		src := record{len(b), append([]byte{}, b...)}
		opts := []func(*Config){}
		for i, opt := range []func(*Config){WithOverride, WithOverwriteWithEmptyValue, WithOverrideEmptySlice, WithSliceDeepCopy, WithAppendSlice} {
			if mask&(1<<i) != 0 {
				opts = append(opts, opt)
			}
		}
		want := record{len(a), append([]byte{}, a...)}
		// Bits follow the option order above.
		const (
			replace = 1 << iota
			empty
			emptySlice
			deep
			appendMode
		)
		override := mask&(replace|empty|deep) != 0
		if (override || len(a) == 0) && (len(b) > 0 || mask&empty != 0) {
			want.N = len(b)
		}
		switch {
		case mask&appendMode != 0:
			want.Values = append(want.Values, b...)
		case mask&deep != 0: // Scalar elements are not settable in v1's element-wise merge.
		case (override || len(a) == 0) && (len(b) > 0 || mask&(empty|emptySlice) != 0):
			want.Values = append([]byte{}, b...)
		}
		if err := Merge(&dst, src, opts...); err != nil || !reflect.DeepEqual(dst, want) {
			t.Fatalf("mask %05b: got %#v want %#v err %v", mask, dst, want, err)
		}
	})
}
