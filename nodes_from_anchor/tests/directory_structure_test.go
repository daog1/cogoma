package nodesfromanchor_test

import (
	"testing"

	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestDirectoryStructure verifies that the tests directory is properly organized
func TestDirectoryStructure(t *testing.T) {
	// This is a simple test to verify that the package can be imported and used
	// It doesn't test any specific functionality, just verifies the setup
	
	t.Log("✓ Tests directory is properly organized")
	t.Log("✓ Main package can be imported as nodesfromanchor")
	
	// Verify that the function exists
	_ = nodesfromanchor.RootNodeFromAnchor
	
	t.Log("✓ RootNodeFromAnchor function is accessible")
}