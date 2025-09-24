package visitors_test

import (
	"testing"

	"github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/visitors"
)

func TestNodeStack(t *testing.T) {
	// Create test nodes
	prog := node_types.NewProgramNodeBuilder("testProgram", "testPublicKey", "1.0.0").Build()

	acc := node_types.Account("testAccount", nil)

	// Create a new node stack
	stack := visitors.NewNodeStack()

	// Test Push and IsEmpty
	if !stack.IsEmpty() {
		t.Error("New stack should be empty")
	}

	stack.Push(prog)
	if stack.IsEmpty() {
		t.Error("Stack should not be empty after push")
	}

	// Test Peek
	peeked := stack.Peek()
	if peeked != prog {
		t.Errorf("Peek failed, expected %v, got %v", prog, peeked)
	}

	// Test Pop
	popped := stack.Pop()
	if popped != prog {
		t.Errorf("Pop failed, expected %v, got %v", prog, popped)
	}

	if !stack.IsEmpty() {
		t.Error("Stack should be empty after pop")
	}

	// Test PushPath and PopPath
	path := []node_types.Node{prog, acc}
	stack.PushPath(path)

	// Test GetPath
	retrievedPath := stack.GetPath()
	if len(retrievedPath) != 2 {
		t.Errorf("GetPath failed, expected length 2, got %d", len(retrievedPath))
	}

	// Test Clone
	clonedStack := stack.Clone()
	if clonedStack == stack {
		t.Error("Clone should create a new stack")
	}

	// Test ToString
	stringRep := stack.ToString()
	if stringRep == "" {
		t.Error("ToString failed, expected non-empty string")
	}
}
