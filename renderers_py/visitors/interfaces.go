package visitors

import (
	node_types "github.com/daog1/cogoma/node_types"
)

// RenderMap defines the interface for render maps
type RenderMap interface {
	Add(path, content string)
}

// Visitor defines the interface for visiting different node types
type Visitor interface {
	VisitRoot(node *node_types.RootNode) RenderMap
	VisitProgram(node node_types.ProgramNode) RenderMap
	VisitAccount(node node_types.AccountNode) RenderMap
	VisitInstruction(node node_types.InstructionNode) RenderMap
	VisitDefinedType(node node_types.DefinedTypeNode) RenderMap
	VisitPda(node node_types.PdaNode) RenderMap
	VisitError(node node_types.ErrorNode) RenderMap
}

// RenderOptions defines options for rendering
type RenderOptions struct {
	// Add options if needed
}
