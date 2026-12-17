package main

import "testing"

func TestExponentGuard(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"n":1e10001}`)); err == nil {
		t.Fatal("Canonicalize() accepted an exponent outside the supported range")
	}
}

func TestEmptyInputRejected(t *testing.T) {
	if _, err := Canonicalize(nil); err == nil {
		t.Fatal("Canonicalize() accepted empty input")
	}
}
