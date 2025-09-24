package visitors

import (
	"github.com/daog1/cogoma/node_types"
)

// RecordLinkablesVisitor records linkable nodes in a LinkableDictionary
type RecordLinkablesVisitor struct {
	linkables *LinkableDictionary
	stack     *NodeStack
}

// NewRecordLinkablesVisitor creates a new record linkables visitor
func NewRecordLinkablesVisitor(linkables *LinkableDictionary) *RecordLinkablesVisitor {
	return &RecordLinkablesVisitor{
		linkables: linkables,
		stack:     NewNodeStack(),
	}
}

// Visit visits a node and records it if it's linkable
func (rlv *RecordLinkablesVisitor) Visit(node node_types.Node) {
	// Check if the node is linkable
	if rlv.isLinkable(node) {
		path := rlv.stack.GetPath() // Get current path
		// Add the current node to the path
		newPath := make(NodePath, len(path)+1)
		copy(newPath, path)
		newPath[len(path)] = node
		rlv.linkables.RecordPath(newPath)

	} else {
		//fmt.Printf("Skipped non-linkable node: %T with kind: %s\n", node, node.Kind())
	}
}

// Push pushes a node onto the stack
func (rlv *RecordLinkablesVisitor) Push(node node_types.Node) {
	rlv.stack.Push(node)
}

// Pop pops a node from the stack
func (rlv *RecordLinkablesVisitor) Pop() {
	rlv.stack.Pop()
}

// isLinkable checks if a node is linkable
func (rlv *RecordLinkablesVisitor) isLinkable(node node_types.Node) bool {
	switch node.Kind() {
	case node_types.NodeKindAccount:
		return true
	case node_types.NodeKindDefinedType:
		return true
	case node_types.NodeKindDefinedTypeLink:
		return true
	case node_types.NodeKindInstructionAccount:
		return true
	case node_types.NodeKindInstructionArgument:
		return true
	case node_types.NodeKindInstruction:
		return true
	case node_types.NodeKindPda:
		return true
	case node_types.NodeKindProgram:
		return true
	default:
		return false
	}
}
