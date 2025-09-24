package fragments

import (
	"strings"
	"testing"
)

func TestGetFieldsPy(t *testing.T) {
	fields := []ProcessedField{
		{FieldName: "name", PyType: "str"},
		{FieldName: "age", PyType: "int"},
	}

	ctx := FieldContext{Fields: fields}
	result := GetFieldsPy(ctx)

	expected := []string{
		"\n    name: str",
		"\n    age: int",
	}

	if len(result.Renders) != len(expected) {
		t.Errorf("Expected %d renders, got %d", len(expected), len(result.Renders))
	}

	for i, exp := range expected {
		if result.Renders[i] != exp {
			t.Errorf("Expected render %d: %q, got: %q", i, exp, result.Renders[i])
		}
	}
}

func TestGetLayoutFields(t *testing.T) {
	fields := []ProcessedField{
		{FieldName: "name", BorshType: "borsh.Utf8"},
		{FieldName: "age", BorshType: "borsh.U32"},
	}

	ctx := FieldContext{Fields: fields}
	result := GetLayoutFields(ctx, "")

	expected := `"name" / borsh.Utf8,
        "age" / borsh.U32`

	if !strings.Contains(result.Code, expected) {
		t.Errorf("Expected layout to contain %q, got: %q", expected, result.Code)
	}
}

func TestGetFieldsDecode(t *testing.T) {
	fields := []ProcessedField{
		{FieldName: "name"},
		{FieldName: "age"},
	}

	ctx := FieldContext{Fields: fields}
	result := GetFieldsDecode(ctx)

	expected := `        name=dec.name,
        age=dec.age`

	if result.Code != expected {
		t.Errorf("Expected decode: %q, got: %q", expected, result.Code)
	}
}

func TestGetArgsToPy(t *testing.T) {
	fields := []ProcessedField{
		{FieldName: "arg1", PyType: "str"},
		{FieldName: "arg2", PyType: "int"},
	}

	ctx := FieldContext{Fields: fields}
	result := GetArgsToPy(ctx)

	expected := `    arg1: str
    arg2: int`

	if result.Code != expected {
		t.Errorf("Expected args: %q, got: %q", expected, result.Code)
	}
}
