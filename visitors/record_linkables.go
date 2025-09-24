package visitors

import (
	"github.com/daog1/cogoma/node_types"
)

// RecordLinkableNodes traverses the node tree and records linkable nodes in the provided visitor's dictionary
func RecordLinkableNodes(node node_types.Node, visitor *RecordLinkablesVisitor) {
	if node == nil {
		return
	}

	// Push the current node onto the stack
	visitor.Push(node)
	defer visitor.Pop()

	// Visit the current node (this will record it if it's linkable)
	visitor.Visit(node)

	// Visit child nodes based on their type
	// We need to check for specific node types that have special child traversal logic
	switch node.Kind() {
	case node_types.NodeKindRoot:
		// For RootNode, visit the program node
		/*if rootNode, ok := node.(interface{ Program() node_types.Node }); ok {
			if program := rootNode.Program(); program != nil {
				RecordLinkableNodes(program, visitor)
			}
		}*/
		if rootNode, ok := node.(*node_types.RootNode); ok {
			children := rootNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindProgram:
		// For ProgramNode, visit all child nodes
		// In node_types, we'll assume the node has methods to get children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		} else if programNode, ok := node.(*node_types.ConcreteProgramNode); ok {
			children := programNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindDefinedType:
		// For DefinedTypeNode, visit the defined type
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindAccount:
		// For AccountNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstruction:
		// For InstructionNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstructionArgument:
		// For InstructionArgumentNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstructionAccount:
		// For InstructionAccountNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	case node_types.NodeKindPda:
		// For PdaNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	default:
		// For all other nodes, visit children if they implement NodeWithChildren
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					RecordLinkableNodes(child, visitor)
				}
			}
		}
	}
}
