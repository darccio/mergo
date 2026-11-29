package mergo_test

import (
	"testing"

	"dario.cat/mergo"
)

type boolStruct struct {
	Flag bool
}

func TestBoolOverride(t *testing.T) {
	dst := boolStruct{Flag: true}
	src := boolStruct{Flag: false}
	if err := mergo.Merge(&dst, src, mergo.WithOverride); err != nil {
		t.Fatalf("Merge returned error: %v", err)
	}
	if dst.Flag != false {
		t.Fatalf("expected Flag to be false after override, got %v", dst.Flag)
	}
}