package visitors

import (
	"github.com/daog1/cogoma/node_types"
)

// SetProgramContextVisitor sets program context on link nodes
type SetProgramContextVisitor struct {
	stack *NodeStack
}

// NewSetProgramContextVisitor creates a new set program context visitor
func NewSetProgramContextVisitor() *SetProgramContextVisitor {
	return &SetProgramContextVisitor{
		stack: NewNodeStack(),
	}
}

// Visit visits a node and sets program context on link nodes
func (spcv *SetProgramContextVisitor) Visit(node node_types.Node) {
	// If this is a link node, set its program context
	if isLinkNode(node) {
		spcv.setProgramContext(node)
	}
}

// Push pushes a node onto the stack
func (spcv *SetProgramContextVisitor) Push(node node_types.Node) {
	spcv.stack.Push(node)
}

// Pop pops a node from the stack
func (spcv *SetProgramContextVisitor) Pop() {
	spcv.stack.Pop()
}

// setProgramContext sets the program context on a link node
func (spcv *SetProgramContextVisitor) setProgramContext(linkNode node_types.Node) {
	// Find the program node from the current path
	path := spcv.stack.GetPath()
	programNode := FindProgramNodeFromPath(path)

	if programNode == nil {
		return
	}

	// Create a program link node
	programLink := node_types.NewProgramLinkNode(programNode.GetName())

	// Set the program on the link node based on its type
	switch linkNode.Kind() {
	case node_types.NodeKindDefinedTypeLink:
		if link, ok := linkNode.(*node_types.DefinedTypeLinkNode); ok {
			link.WithProgram(programLink)

		}
	case node_types.NodeKindAccountLink:
		if link, ok := linkNode.(*node_types.AccountLinkNode); ok {
			link.WithProgram(programLink)
		}
	case node_types.NodeKindPdaLink:
		if link, ok := linkNode.(*node_types.PdaLinkNode); ok {
			link.WithProgram(programLink)
		}
	case node_types.NodeKindInstructionLink:
		if link, ok := linkNode.(*node_types.InstructionLinkNode); ok {
			link.WithProgram(programLink)
		}
	}
}

// SetProgramContextOnLinks traverses the node tree and sets program context on all link nodes
func SetProgramContextOnLinks(node node_types.Node, visitor *SetProgramContextVisitor) {
	if node == nil {
		return
	}

	// Push the current node onto the stack
	visitor.Push(node)
	defer visitor.Pop()

	// Visit the current node
	visitor.Visit(node)

	// Visit child nodes based on their type
	switch node.Kind() {
	case node_types.NodeKindRoot:
		// For RootNode, visit the program node
		if rootNode, ok := node.(interface{ Program() node_types.Node }); ok {
			if program := rootNode.Program(); program != nil {
				SetProgramContextOnLinks(program, visitor)
			}
		}
	case node_types.NodeKindProgram:
		// For ProgramNode, visit all child nodes
		if programNode, ok := node.(*node_types.ConcreteProgramNode); ok {
			children := programNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindDefinedType:
		// For DefinedTypeNode, visit the defined type
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		} else if childrenMethod, ok := node.(interface{ Children() []node_types.Node }); ok {
			children := childrenMethod.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindAccount:
		// For AccountNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		} else if childrenMethod, ok := node.(interface{ Children() []node_types.Node }); ok {
			children := childrenMethod.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstruction:
		// For InstructionNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		} else if childrenMethod, ok := node.(interface{ Children() []node_types.Node }); ok {
			children := childrenMethod.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstructionArgument:
		// For InstructionArgumentNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindInstructionAccount:
		// For InstructionAccountNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	case node_types.NodeKindPda:
		// For PdaNode, visit children
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		}
	default:
		// For all other nodes, try to visit children
		// First try the NodeWithChildren interface
		if childrenNode, ok := node.(node_types.NodeWithChildren[node_types.Node]); ok {
			children := childrenNode.Children()
			for _, child := range children {
				if child != nil {
					SetProgramContextOnLinks(child, visitor)
				}
			}
		} else {
			// Try to call Children method directly if it exists
			if childrenMethod, ok := node.(interface{ Children() []node_types.Node }); ok {
				children := childrenMethod.Children()
				for _, child := range children {
					if child != nil {
						SetProgramContextOnLinks(child, visitor)
					}
				}
			}
		}
	}
}
