package main

import (
	"strings"
	"testing"
)

func TestCanonicalizeSortsObjectKeys(t *testing.T) {
	input := []byte(`{"b":1,"a":{"z":true,"y":null}}`)
	got, err := Canonicalize(input)
	if err != nil {
		t.Fatalf("Canonicalize() error = %v", err)
	}
	want := `{"a":{"y":null,"z":true},"b":1}`
	if string(got) != want {
		t.Fatalf("Canonicalize() = %s, want %s", got, want)
	}
}

func TestNormalizeNumbers(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{name: "exponent", input: `{"n":1.2300e2}`, want: `{"n":123}`},
		{name: "negative zero", input: `{"n":-0.0}`, want: `{"n":0}`},
		{name: "small decimal", input: `{"n":0.00100}`, want: `{"n":0.001}`},
		{name: "integer zeros", input: `{"n":1000}`, want: `{"n":1000}`},
		{name: "negative exponent", input: `{"n":1e-7}`, want: `{"n":0.0000001}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Canonicalize([]byte(tc.input))
			if err != nil {
				t.Fatalf("Canonicalize() error = %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("Canonicalize() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestPreservesArrayOrderAndStrings(t *testing.T) {
	input := []byte(`{"s":"<tag>&","xs":[3,1,2]}`)
	got, err := Canonicalize(input)
	if err != nil {
		t.Fatalf("Canonicalize() error = %v", err)
	}
	want := `{"s":"<tag>&","xs":[3,1,2]}`
	if string(got) != want {
		t.Fatalf("Canonicalize() = %s, want %s", got, want)
	}
}

func TestRejectsTrailingValue(t *testing.T) {
	_, err := Canonicalize([]byte(`{} {}`))
	if err == nil || !strings.Contains(err.Error(), "multiple top-level") {
		t.Fatalf("Canonicalize() error = %v, want multiple top-level error", err)
	}
}
