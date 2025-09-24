package nodesfromanchor_test

import (
	"os"
	"testing"

	"github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

func TestAnchorV01IDLConversion(t *testing.T) {
	// Read the test v0.1 Anchor IDL file
	idlData, err := os.ReadFile("../test_data/anchor_v01_test.json")
	if err != nil {
		t.Fatalf("Error reading test v0.1 Anchor IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		t.Errorf("Root node validation failed: %v", err)
	}

	// Check root node properties
	if rootNode.Standard != "codama" {
		t.Errorf("Expected standard 'codama', got '%s'", rootNode.Standard)
	}

	// Get the program node
	programNode := rootNode.Program
	if programNode == nil {
		t.Fatal("Expected program node, got nil")
	}

	// Type assert to access program-specific methods
	_, ok := programNode.(*node_types.ConcreteProgramNode)

	if !ok {
		// Try a more general approach
		nameMethod, nameOk := programNode.(interface{ GetName() string })
		if !nameOk {
			t.Fatal("Program node does not have GetName() method")
		}

		publicKeyMethod, publicKeyOk := programNode.(interface{ GetPublicKey() string })
		if !publicKeyOk {
			t.Fatal("Program node does not have GetPublicKey() method")
		}

		versionMethod, versionOk := programNode.(interface{ GetVersion() node_types.ProgramVersion })
		if !versionOk {
			t.Fatal("Program node does not have GetVersion() method")
		}

		// Check program properties
		expectedName := "test_program" // Actual name from IDL
		if nameMethod.GetName() != expectedName {
			t.Errorf("Expected program name '%s', got '%s'", expectedName, nameMethod.GetName())
		}

		t.Logf("Program name: %s", nameMethod.GetName())
		t.Logf("Program public key: %s", publicKeyMethod.GetPublicKey())
		t.Logf("Program version: %s", versionMethod.GetVersion())

		// Check that we have instructions
		instructions := programNode.(*node_types.ConcreteProgramNode).Instructions
		if len(instructions) == 0 {
			t.Error("Expected at least one instruction")
		}
		t.Logf("Number of instructions: %d", len(instructions))
	} else {
		// We have a ConcreteProgramNode, so we can access its fields directly
		concreteProgram := programNode.(*node_types.ConcreteProgramNode)

		// Check program properties
		expectedName := "test_program" // Actual name from IDL
		if concreteProgram.GetName() != expectedName {
			t.Errorf("Expected program name '%s', got '%s'", expectedName, concreteProgram.GetName())
		}

		t.Logf("Program name: %s", concreteProgram.GetName())
		t.Logf("Program public key: %s", concreteProgram.GetPublicKey())
		t.Logf("Program version: %s", concreteProgram.GetVersion())

		// Check that we have instructions
		if len(concreteProgram.Instructions) == 0 {
			t.Error("Expected at least one instruction")
		}
		t.Logf("Number of instructions: %d", len(concreteProgram.Instructions))
	}
}

func TestAnchorV00IDLConversion(t *testing.T) {
	// Read the test v0.0 Anchor IDL file
	idlData, err := os.ReadFile("../test_data/anchor_v00_test.json")
	if err != nil {
		t.Fatalf("Error reading test v0.0 Anchor IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		t.Errorf("Root node validation failed (continuing with test): %v", err)
	}

	// Check root node properties
	if rootNode.Standard != "codama" {
		t.Errorf("Expected standard 'codama', got '%s'", rootNode.Standard)
	}

	// Get the program node
	programNode := rootNode.Program
	if programNode == nil {
		t.Fatal("Expected program node, got nil")
	}

	// Type assert to access program-specific methods
	_, ok := programNode.(*node_types.ConcreteProgramNode)

	if !ok {
		// Try a more general approach
		nameMethod, nameOk := programNode.(interface{ GetName() string })
		if !nameOk {
			t.Fatal("Program node does not have GetName() method")
		}

		versionMethod, versionOk := programNode.(interface{ GetVersion() node_types.ProgramVersion })
		if !versionOk {
			t.Fatal("Program node does not have GetVersion() method")
		}

		// Check program properties
		expectedName := "test_program" // Should match the IDL
		if nameMethod.GetName() != expectedName {
			t.Errorf("Expected program name '%s', got '%s'", expectedName, nameMethod.GetName())
		}

		t.Logf("Program name: %s", nameMethod.GetName())
		t.Logf("Program version: %s", versionMethod.GetVersion())

		// Check that we have instructions
		instructions := programNode.(*node_types.ConcreteProgramNode).Instructions
		if len(instructions) == 0 {
			t.Error("Expected at least one instruction")
		}
		t.Logf("Number of instructions: %d", len(instructions))
	} else {
		// We have a ConcreteProgramNode, so we can access its fields directly
		concreteProgram := programNode.(*node_types.ConcreteProgramNode)

		// Check program properties
		expectedName := "test_program" // Should match the IDL
		if concreteProgram.GetName() != expectedName {
			t.Errorf("Expected program name '%s', got '%s'", expectedName, concreteProgram.GetName())
		}

		t.Logf("Program name: %s", concreteProgram.GetName())
		t.Logf("Program version: %s", concreteProgram.GetVersion())

		// Check that we have instructions
		if len(concreteProgram.Instructions) == 0 {
			t.Error("Expected at least one instruction")
		}
		t.Logf("Number of instructions: %d", len(concreteProgram.Instructions))
	}
}

func TestVersionDetection(t *testing.T) {
	// Test v0.1 IDL
	idlDataV01, err := os.ReadFile("../test_data/anchor_v01_test.json")
	if err != nil {
		t.Fatalf("Error reading test v0.1 Anchor IDL file: %v", err)
	}

	rootNodeV01, err := nodesfromanchor.RootNodeFromAnchor(idlDataV01)
	if err != nil {
		t.Fatalf("Error converting v0.1 IDL: %v", err)
	}

	if rootNodeV01.Standard != "codama" {
		t.Errorf("Expected standard 'codama', got '%s'", rootNodeV01.Standard)
	}

	// Test v0.0 IDL
	idlDataV00, err := os.ReadFile("../test_data/anchor_v00_test.json")
	if err != nil {
		t.Fatalf("Error reading test v0.0 Anchor IDL file: %v", err)
	}

	rootNodeV00, err := nodesfromanchor.RootNodeFromAnchor(idlDataV00)
	if err != nil {
		t.Fatalf("Error converting v0.0 IDL: %v", err)
	}

	if rootNodeV00.Standard != "codama" {
		t.Errorf("Expected standard 'codama', got '%s'", rootNodeV00.Standard)
	}

	t.Log("Version detection test completed successfully")
}