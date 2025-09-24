package typeNodes

import (
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
)

func TestEnumTypeNode(t *testing.T) {
	// Create enum type node
	enumType := node_types.Enum(
		node_types.EnumEmpty("variant1"),
		node_types.EnumEmpty("variant2"),
	)

	// Test basic properties
	if enumType.Kind() != node_types.NodeKindEnumType {
		t.Errorf("Expected kind %s, got %s", node_types.NodeKindEnumType, enumType.Kind())
	}

	// Test variants
	variants := enumType.GetVariants()
	if len(variants) != 2 {
		t.Errorf("Expected 2 variants, got %d", len(variants))
	}

	// Test size
	size := enumType.GetSize()
	if size.Kind() != node_types.NodeKindNumberType {
		t.Errorf("Expected size kind %s, got %s", node_types.NodeKindNumberType, size.Kind())
	}

	// Test validation
	if err := enumType.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Test IsScalarEnum
	if !enumType.IsScalarEnum() {
		t.Error("Expected enum to be scalar")
	}

	// Test IsDataEnum
	if enumType.IsDataEnum() {
		t.Error("Expected enum not to be data enum")
	}

	// Test Clone
	cloned := enumType.Clone()
	if cloned.Kind() != enumType.Kind() {
		t.Error("Cloned node has different kind")
	}

	// Test WithSize
	newSize := node_types.U16()
	enumWithSize := enumType.WithSize(*newSize)
	if enumWithSize.GetSize().Format != node_types.NumberFormatU16 {
		t.Error("Failed to set new size")
	}
}

func TestEnumTypeNodeWithDataVariants(t *testing.T) {
	// Create enum type node with data variants
	structType := node_types.Struct(
		node_types.Field("field1", node_types.U32()),
	)
	enumType := node_types.Enum(
		node_types.NewEnumStructVariantTypeNode("structVariant", structType),
		node_types.EnumEmpty("emptyVariant"),
	)

	// Test basic properties
	if enumType.Kind() != node_types.NodeKindEnumType {
		t.Errorf("Expected kind %s, got %s", node_types.NodeKindEnumType, enumType.Kind())
	}

	// Test variants
	variants := enumType.GetVariants()
	if len(variants) != 2 {
		t.Errorf("Expected 2 variants, got %d", len(variants))
	}

	// Test validation
	if err := enumType.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Test IsScalarEnum
	if enumType.IsScalarEnum() {
		t.Error("Expected enum not to be scalar")
	}

	// Test IsDataEnum
	if !enumType.IsDataEnum() {
		t.Error("Expected enum to be data enum")
	}
}

func TestEnumTypeNodeWithTupleVariants(t *testing.T) {
	// Create enum type node with tuple variant
	tupleType := node_types.Tuple(node_types.U32(), node_types.U16())
	enumType := node_types.Enum(
		node_types.NewEnumTupleVariantTypeNode("tupleVariant", tupleType),
	)

	// Test basic properties
	if enumType.Kind() != node_types.NodeKindEnumType {
		t.Errorf("Expected kind %s, got %s", node_types.NodeKindEnumType, enumType.Kind())
	}

	// Test variants
	variants := enumType.GetVariants()
	if len(variants) != 1 {
		t.Errorf("Expected 1 variant, got %d", len(variants))
	}

	// Test validation
	if err := enumType.Validate(); err != nil {
		t.Errorf("Validation failed: %v", err)
	}

	// Test IsScalarEnum
	if enumType.IsScalarEnum() {
		t.Error("Expected enum not to be scalar")
	}

	// Test IsDataEnum
	if !enumType.IsDataEnum() {
		t.Error("Expected enum to be data enum")
	}
}

func TestEnumTypeNodeValidation(t *testing.T) {
	// Test with no variants
	enumType := node_types.Enum()

	// Validation should fail
	if err := enumType.Validate(); err == nil {
		t.Error("Expected validation to fail when enum has no variants")
	}
}

func TestEnumTypeNodeBuilder(t *testing.T) {
	// Create enum type node using builder
	builder := node_types.NewEnumTypeNodeBuilder()
	enumType, err := builder.
		AddVariant(node_types.EnumEmpty("variant1")).
		AddVariant(node_types.EnumEmpty("variant2")).
		Build()

	if err != nil {
		t.Errorf("Builder failed: %v", err)
	}

	// Test basic properties
	if enumType.Kind() != node_types.NodeKindEnumType {
		t.Errorf("Expected kind %s, got %s", node_types.NodeKindEnumType, enumType.Kind())
	}

	// Test variants
	variants := enumType.GetVariants()
	if len(variants) != 2 {
		t.Errorf("Expected 2 variants, got %d", len(variants))
	}

	// Test with size
	size := node_types.U16()
	enumTypeWithSize, err := builder.WithSize(*size).Build()

	if err != nil {
		t.Errorf("Builder with size failed: %v", err)
	}

	if enumTypeWithSize.GetSize().Format != node_types.NumberFormatU16 {
		t.Error("Failed to set size with builder")
	}
}
