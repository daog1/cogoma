package v00_test

import (
	"testing"

	v00 "github.com/daog1/cogoma/nodes_from_anchor/v00"
	node_types "github.com/daog1/cogoma/node_types"
)

func TestEnumTypeNodeFromAnchorV00(t *testing.T) {
	// Test case 1: Simple enum with empty variants
	variantsData := []interface{}{
		map[string]interface{}{
			"name": "variant1",
		},
		map[string]interface{}{
			"name": "variant2",
		},
	}

	typeMap := map[string]interface{}{
		"kind":     "enum",
		"variants": variantsData,
	}

	result, err := v00.TypeNodeFromAnchorV00(typeMap)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	enumNode, ok := result.(*node_types.EnumTypeNode)
	if !ok {
		t.Fatalf("Expected EnumTypeNode, got %T", result)
	}

	if len(enumNode.GetVariants()) != 2 {
		t.Errorf("Expected 2 variants, got %d", len(enumNode.GetVariants()))
	}

	// Test case 2: Enum with struct variants
	structVariantsData := []interface{}{
		map[string]interface{}{
			"name": "structVariant",
			"fields": []interface{}{
				map[string]interface{}{
					"name": "field1",
					"type": "u8",
				},
				map[string]interface{}{
					"name": "field2",
					"type": "string",
				},
			},
		},
	}

	structTypeMap := map[string]interface{}{
		"kind":     "enum",
		"variants": structVariantsData,
	}

	result2, err := v00.TypeNodeFromAnchorV00(structTypeMap)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	enumNode2, ok := result2.(*node_types.EnumTypeNode)
	if !ok {
		t.Fatalf("Expected EnumTypeNode, got %T", result2)
	}

	if len(enumNode2.GetVariants()) != 1 {
		t.Errorf("Expected 1 variant, got %d", len(enumNode2.GetVariants()))
	}

	// Test case 3: Enum with tuple variants
	tupleVariantsData := []interface{}{
		map[string]interface{}{
			"name": "tupleVariant",
			"fields": []interface{}{
				"u8",
				"string",
			},
		},
	}

	tupleTypeMap := map[string]interface{}{
		"kind":     "enum",
		"variants": tupleVariantsData,
	}

	result3, err := v00.TypeNodeFromAnchorV00(tupleTypeMap)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	enumNode3, ok := result3.(*node_types.EnumTypeNode)
	if !ok {
		t.Fatalf("Expected EnumTypeNode, got %T", result3)
	}

	if len(enumNode3.GetVariants()) != 1 {
		t.Errorf("Expected 1 variant, got %d", len(enumNode3.GetVariants()))
	}

	// Test case 4: Enum with size specification
	sizedVariantsData := []interface{}{
		map[string]interface{}{
			"name": "variant1",
		},
	}

	sizedTypeMap := map[string]interface{}{
		"kind":     "enum",
		"variants": sizedVariantsData,
		"size":     "u16",
	}

	result4, err := v00.TypeNodeFromAnchorV00(sizedTypeMap)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	enumNode4, ok := result4.(*node_types.EnumTypeNode)
	if !ok {
		t.Fatalf("Expected EnumTypeNode, got %T", result4)
	}

	// Note: We can't directly check the size without exposing more methods
	// But we can verify it's a valid enum node
	if len(enumNode4.GetVariants()) != 1 {
		t.Errorf("Expected 1 variant, got %d", len(enumNode4.GetVariants()))
	}
}