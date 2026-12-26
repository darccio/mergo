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
