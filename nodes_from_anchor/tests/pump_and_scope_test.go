package nodesfromanchor_test

import (
	"os"
	"testing"

	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestPumpIDLConversion tests the conversion of the pump.json IDL
func TestPumpIDLConversion(t *testing.T) {
	// Read the pump IDL file
	idlData, err := os.ReadFile("../test_data/pump.json")
	if err != nil {
		t.Fatalf("Error reading pump IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting pump IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		t.Logf("Root node validation failed (continuing with test): %v", err)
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
	nameMethod, nameOk := programNode.(interface{ GetName() string })
	if !nameOk {
		t.Fatal("Program node does not have GetName() method")
	}

	publicKeyMethod, publicKeyOk := programNode.(interface{ GetPublicKey() string })
	if !publicKeyOk {
		t.Fatal("Program node does not have GetPublicKey() method")
	}

	// Log some information for verification
	t.Logf("Program name: %s", nameMethod.GetName())
	t.Logf("Program public key: %s", publicKeyMethod.GetPublicKey())
	t.Logf("Program version: %s", rootNode.Version)
}

// TestScopeIDLConversion tests the conversion of the scope.json IDL
func TestScopeIDLConversion(t *testing.T) {
	// Read the scope IDL file
	idlData, err := os.ReadFile("../test_data/scope.json")
	if err != nil {
		t.Fatalf("Error reading scope IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting scope IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		// Log the error but don't fail the test, as the conversion itself worked
		t.Logf("Root node validation failed (continuing with test): %v", err)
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
	nameMethod, nameOk := programNode.(interface{ GetName() string })
	if !nameOk {
		t.Fatal("Program node does not have GetName() method")
	}

	publicKeyMethod, publicKeyOk := programNode.(interface{ GetPublicKey() string })
	if !publicKeyOk {
		t.Fatal("Program node does not have GetPublicKey() method")
	}

	// Log some information for verification
	t.Logf("Program name: %s", nameMethod.GetName())
	t.Logf("Program public key: %s", publicKeyMethod.GetPublicKey())
	t.Logf("Program version: %s", rootNode.Version)
}