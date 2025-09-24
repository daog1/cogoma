package v00_test

import (
	"testing"

	v00 "github.com/daog1/cogoma/nodes_from_anchor/v00"
	node_types "github.com/daog1/cogoma/node_types"
)

func TestFullEnumTypeParsing(t *testing.T) {
	// Test parsing a complete enum type through the main TypeNodeFromAnchorV00 function
	enumType := map[string]interface{}{
		"kind": "enum",
		"variants": []interface{}{
			map[string]interface{}{
				"name": "emptyVariant",
			},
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
			map[string]interface{}{
				"name": "tupleVariant",
				"fields": []interface{}{
					"u32",
					"bool",
				},
			},
		},
		"size": "u16",
	}

	result, err := v00.TypeNodeFromAnchorV00(enumType)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	enumNode, ok := result.(*node_types.EnumTypeNode)
	if !ok {
		t.Fatalf("Expected EnumTypeNode, got %T", result)
	}

	if len(enumNode.GetVariants()) != 3 {
		t.Errorf("Expected 3 variants, got %d", len(enumNode.GetVariants()))
	}

	// Check variant types
	variants := enumNode.GetVariants()
	if variants[0].Kind() != node_types.NodeKindEnumEmptyVariantType {
		t.Errorf("Expected first variant to be EnumEmptyVariantType, got %s", variants[0].Kind())
	}
	if variants[1].Kind() != node_types.NodeKindEnumStructVariantType {
		t.Errorf("Expected second variant to be EnumStructVariantType, got %s", variants[1].Kind())
	}
	if variants[2].Kind() != node_types.NodeKindEnumTupleVariantType {
		t.Errorf("Expected third variant to be EnumTupleVariantType, got %s", variants[2].Kind())
	}

	// Check that the enum node has the correct size
	// Note: We can't directly check the size without exposing more methods
	// But we can verify it's a valid enum node with the right structure
}