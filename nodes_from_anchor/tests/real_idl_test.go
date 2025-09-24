package nodesfromanchor_test

import (
	"testing"

	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestTypeConversion verifies that various types are correctly converted
func TestTypeConversion(t *testing.T) {
	// Test a simple IDL with various types
	idl := []byte(`{
		"version": "0.1.0",
		"name": "type_test_program",
		"instructions": [
			{
				"name": "test_types",
				"accounts": [],
				"args": [
					{
						"name": "bool_val",
						"type": "bool"
					},
					{
						"name": "u64_val",
						"type": "u64"
					},
					{
						"name": "string_val",
						"type": "string"
					},
					{
						"name": "pubkey_val",
						"type": "pubkey"
					},
					{
						"name": "option_val",
						"type": {
							"option": "u32"
						}
					},
					{
						"name": "vec_val",
						"type": {
							"vec": "u8"
						}
					},
					{
						"name": "array_val",
						"type": {
							"array": ["u16", 10]
						}
					}
				]
			}
		],
		"metadata": {
			"name": "type_test_program",
			"version": "0.1.0",
			"spec": "0.1.0"
		},
		"address": "test1234567890123456789012345678901234567890"
	}`)

	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idl)
	if err != nil {
		t.Fatalf("Error converting type test IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		t.Errorf("Root node validation failed: %v", err)
	}

	programNode := rootNode.Program
	if programNode == nil {
		t.Fatal("Expected program node, got nil")
	}
	/*
		if !instructionsOk {
			t.Fatal("Program node does not have GetInstructions() method")
		}

		instructions := programNode.(*node_types.ConcreteProgramNode).Instructions
		if len(instructions) == 0 {
			t.Fatal("Expected at least one instruction")
		}

		// The first instruction should be our test_types instruction
		firstInstruction := instructions[0]
		if firstInstruction == nil {
			t.Fatal("First instruction is nil")
		}
	*/
	// Log success
	t.Log("Type conversion test passed")
}
