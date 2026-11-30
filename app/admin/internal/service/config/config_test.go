package config

import (
	"strings"
	"testing"
)

func TestValidateValue(t *testing.T) {
	tests := []struct {
		name      string
		valueType string
		value     string
		wantError bool
	}{
		{name: "string", valueType: "string", value: "hello"},
		{name: "empty string", valueType: "string", value: ""},
		{name: "int", valueType: "int", value: "42"},
		{name: "negative int", valueType: "int", value: "-7"},
		{name: "bad int", valueType: "int", value: "4.2", wantError: true},
		{name: "bool true", valueType: "bool", value: "true"},
		{name: "bad bool", valueType: "bool", value: "1", wantError: true},
		{name: "json object", valueType: "json", value: `{"a":1}`},
		{name: "bad json", valueType: "json", value: "{", wantError: true},
		{name: "unknown type", valueType: "float", value: "1", wantError: true},
		{name: "string at limit", valueType: "string", value: strings.Repeat("a", 1024)},
		{name: "string too long", valueType: "string", value: strings.Repeat("a", 1025), wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateValue(test.valueType, test.value)
			if (err != nil) != test.wantError {
				t.Fatalf("validateValue(%q, %q) error = %v, want error %v", test.valueType, test.value, err, test.wantError)
			}
		})
	}
}

func TestConvert(t *testing.T) {
	if got, err := convert("string", "abc"); err != nil || got != "abc" {
		t.Fatalf("string convert = %v, %v", got, err)
	}
	if got, err := convert("int", " 12 "); err != nil || got != int64(12) {
		t.Fatalf("int convert = %v, %v", got, err)
	}
	if got, err := convert("bool", "true"); err != nil || got != true {
		t.Fatalf("bool convert = %v, %v", got, err)
	}
	value, err := convert("json", `{"name":"x"}`)
	if err != nil {
		t.Fatalf("json convert: %v", err)
	}
	object, ok := value.(map[string]any)
	if !ok || object["name"] != "x" {
		t.Fatalf("json convert = %#v", value)
	}
	if got, err := convert("bool", "false"); err != nil || got != false {
		t.Fatalf("bool false convert = %v, %v", got, err)
	}
	if _, err = convert("int", "x"); err == nil {
		t.Fatal("bad int conversion should fail")
	}
}
