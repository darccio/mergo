package mergo_test

import (
	"testing"

	"dario.cat/mergo"
)

func TestMergePreservesCyclicMapValues(t *testing.T) {
	var value any
	value = &value
	dst := map[string]any{}
	if err := mergo.Merge(&dst, map[string]any{"value": value}); err != nil {
		t.Fatal(err)
	}
	if dst["value"] != &value {
		t.Fatal("merge did not copy the pointer for a missing key")
	}
	if err := mergo.Merge(&dst, map[string]any{"value": 1}); err != nil {
		t.Fatal(err)
	}
	if dst["value"] != &value {
		t.Fatal("merge treated the existing cycle as empty")
	}
}

func TestMapOverridesWithCyclicSource(t *testing.T) {
	var value any
	value = &value
	dst := map[string]any{"value": 1}
	if err := mergo.Map(&dst, struct{ Value any }{value}, mergo.WithOverride); err != nil {
		t.Fatal(err)
	}
	if dst["value"] != &value {
		t.Fatal("map treated the source cycle as empty")
	}
}

func TestMapNilInterfaceWithOverride(t *testing.T) {
	dst := map[string]any{"value": 42}
	src := struct{ Value any }{nil}
	if err := mergo.Map(&dst, src, mergo.WithOverride); err != nil {
		t.Fatal(err)
	}
	if dst["value"] != 42 {
		t.Fatalf("nil interface overwrote existing value: got %v, want 42", dst["value"])
	}
}
