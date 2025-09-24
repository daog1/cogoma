package visitors_test

import (
	"testing"

	"github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/visitors"
)

func TestNodePath(t *testing.T) {
	// Create test nodes
	prog := node_types.NewProgramNodeBuilder("testProgram", "testPublicKey", "1.0.0").Build()

	acc := node_types.Account("testAccount", nil)

	// Create a path
	path := visitors.NodePath{prog, acc}

	// Test GetLastNodeFromPath
	lastNode := visitors.GetLastNodeFromPath(path)
	if lastNode != acc {
		t.Errorf("GetLastNodeFromPath failed, expected %v, got %v", acc, lastNode)
	}

	// Test FindFirstNodeFromPath
	firstNode := visitors.FindFirstNodeFromPath(path, []node_types.NodeKind{node_types.NodeKindAccount})
	if firstNode != acc {
		t.Errorf("FindFirstNodeFromPath failed, expected %v, got %v", acc, firstNode)
	}

	// Test FindLastNodeFromPath
	lastNodeFound := visitors.FindLastNodeFromPath(path, []node_types.NodeKind{node_types.NodeKindAccount})
	if lastNodeFound != acc {
		t.Errorf("FindLastNodeFromPath failed, expected %v, got %v", acc, lastNodeFound)
	}

	// Test IsFilledNodePath
	if !visitors.IsFilledNodePath(path) {
		t.Error("IsFilledNodePath failed, expected true")
	}

	// Test NodePathToStringArray
	stringArray := visitors.NodePathToStringArray(path)
	if len(stringArray) != 2 {
		t.Errorf("NodePathToStringArray failed, expected length 2, got %d", len(stringArray))
	}

	// Test NodePathToString
	stringRep := visitors.NodePathToString(path)
	if stringRep == "" {
		t.Error("NodePathToString failed, expected non-empty string")
	}
}
