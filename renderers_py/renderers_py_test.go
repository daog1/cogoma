package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bytedance/sonic"
	node_types "github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

func TestBasic(t *testing.T) {
	// Basic test to ensure the package compiles and basic functionality works
	renderMap := visitors.NewFileRenderMap()
	renderMap.Add("test.py", "# Test file")

	// Just check that we can create and add to render map
	if renderMap == nil {
		t.Error("Expected render map to be created")
	}
}

func TestIntegrationWithSystemIDL(t *testing.T) {
	// Read the system IDL file
	idlPath := filepath.Join("..", "codama-py-ts", "e2e", "system", "idl.json")
	idlData, err := os.ReadFile(idlPath)
	if err != nil {
		t.Skipf("Skipping integration test: could not read IDL file %s: %v", idlPath, err)
	}

	// Parse the IDL (this is already in Cogoma node format, not raw Anchor IDL)
	jsonRoot, err := sonic.Get(idlData)
	if err != nil {
		t.Fatalf("Failed to parse IDL JSON: %v", err)
	}

	rootNode, err := node_types.FromJSONRoot(&jsonRoot)
	if err != nil {
		t.Fatalf("Failed to parse IDL using FromJSONRoot: %v", err)
	}

	// Debug: Check program info
	t.Logf("Program name: %s", rootNode.Program.GetName())
	t.Logf("Program version: %s", rootNode.Program.GetVersion())

	// Debug: Check what accounts are in the program
	accounts := rootNode.Program.GetAccounts()
	t.Logf("System IDL has %d accounts", len(accounts))
	for _, account := range accounts {
		t.Logf("  Account: %s", account.GetName())
	}

	// Debug: Check instructions
	instructions := rootNode.Program.GetInstructions()
	t.Logf("System IDL has %d instructions", len(instructions))
	for _, instruction := range instructions {
		t.Logf("  Instruction: %s", instruction.GetName())
	}

	// Debug: Check defined types
	definedTypes := rootNode.Program.GetDefinedTypes()
	t.Logf("System IDL has %d defined types", len(definedTypes))
	for _, definedType := range definedTypes {
		t.Logf("  DefinedType: %s", definedType.GetName())
	}

	// Create render options
	options := &common.RenderOptions{
		DeleteFolderBeforeRendering: func() *bool { b := true; return &b }(),
	}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the root node
	renderMap := visitor.VisitRoot(rootNode)
	if renderMap == nil {
		t.Error("Expected render map to be created")
	}

	// Check that files were generated
	files := renderMap.(*visitors.FileRenderMap).Keys()
	t.Logf("System IDL generated %d files", len(files))
	for _, file := range files {
		t.Logf("  %s", file)
	}
	if len(files) == 0 {
		t.Error("Expected at least one file to be generated")
	}

	// Check for expected account files
	foundNonce := false
	for _, file := range files {
		if file == "accounts/nonce.py" {
			foundNonce = true
			break
		}
	}

	if !foundNonce {
		t.Error("Expected to find accounts/nonce.py in generated files")
	}
}

func TestIntegrationWithAnchorIDL(t *testing.T) {
	// Read the anchor IDL file
	idlPath := filepath.Join("..", "codama-py-ts", "e2e", "anchor", "idl.json")
	idlData, err := os.ReadFile(idlPath)
	if err != nil {
		t.Skipf("Skipping integration test: could not read IDL file %s: %v", idlPath, err)
	}

	// Parse the IDL
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Failed to parse IDL: %v", err)
	}

	// Create render options
	options := &common.RenderOptions{
		DeleteFolderBeforeRendering: func() *bool { b := true; return &b }(),
	}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the root node
	renderMap := visitor.VisitRoot(rootNode)
	if renderMap == nil {
		t.Error("Expected render map to be created")
	}

	// Check that files were generated
	files := renderMap.(*visitors.FileRenderMap).Keys()
	if len(files) == 0 {
		t.Error("Expected at least one file to be generated")
	}

	t.Logf("Generated %d files", len(files))
	for _, file := range files {
		t.Logf("  %s", file)
	}
}
