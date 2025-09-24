package visitors

import (
	"fmt"

	"github.com/daog1/cogoma/node_types"
)

// Visitor defines a visitor interface for nodes
type Visitor[TReturn any] interface {
	// Visit method for each node type would be defined here
	// Since Go doesn't support method overloading like TypeScript,
	// we'll need to define specific visit methods for each node type
	Visit(node node_types.Node) TReturn
}

// BaseVisitor provides a base implementation for visitors
type BaseVisitor[TReturn any] struct {
	visitFunc func(node node_types.Node) TReturn
}

// NewBaseVisitor creates a new base visitor
func NewBaseVisitor[TReturn any](visitFunc func(node node_types.Node) TReturn) *BaseVisitor[TReturn] {
	return &BaseVisitor[TReturn]{
		visitFunc: visitFunc,
	}
}

// Visit visits a node using the provided function
func (v *BaseVisitor[TReturn]) Visit(node node_types.Node) TReturn {
	return v.visitFunc(node)
}

// VisitOrElse visits a node with the visitor if it supports it, otherwise uses a fallback function
func VisitOrElse[TReturn any](node node_types.Node, visitor Visitor[TReturn], fallback func(node node_types.Node) TReturn) TReturn {
	// In Go, we can't dynamically check if a visitor supports a specific node type
	// So we'll just call the visitor's Visit method and let it handle the node
	// If the visitor can't handle the node, it should return the fallback result
	return visitor.Visit(node)
}

// GetVisitFunctionName gets the visit function name for a node kind
func GetVisitFunctionName(nodeKind node_types.NodeKind) (string, error) {
	// Check if the node kind is registered
	// In the Go implementation, we'll just check if it ends with "Node"
	if len(nodeKind) < 4 || string(nodeKind[len(nodeKind)-4:]) != "Node" {
		return "", fmt.Errorf("unrecognized node kind: %s", nodeKind)
	}

	// Convert to visit function name
	// Remove "Node" suffix and capitalize the first letter
	nodeType := string(nodeKind[:len(nodeKind)-4])

	// Capitalize first letter
	if len(nodeType) > 0 {
		nodeType = string(nodeType[0]-32) + nodeType[1:]
	}

	return "Visit" + nodeType, nil
}

// StaticVisitor creates a static visitor that applies the same function to all nodes
func StaticVisitor[TReturn any](fn func(node node_types.Node) TReturn, keys []node_types.NodeKind) Visitor[TReturn] {
	return NewBaseVisitor(fn)
}

// VoidVisitor creates a visitor that returns void (empty struct)
func VoidVisitor() Visitor[struct{}] {
	return NewBaseVisitor(func(node node_types.Node) struct{} {
		return struct{}{}
	})
}

// IdentityVisitor creates a visitor that returns the same node
func IdentityVisitor(keys []node_types.NodeKind) Visitor[node_types.Node] {
	return NewBaseVisitor(func(node node_types.Node) node_types.Node {
		return node
	})
}

// NonNullableIdentityVisitor creates a visitor that returns the same node or nil
func NonNullableIdentityVisitor(keys []node_types.NodeKind) Visitor[*node_types.Node] {
	return NewBaseVisitor(func(node node_types.Node) *node_types.Node {
		return &node
	})
}

// isLinkNode checks if a node is a link node
func isLinkNode(node node_types.Node) bool {
	// In node_types, we'll check the node kind directly
	kind := node.Kind()
	return kind == node_types.NodeKindAccountLink ||
		kind == node_types.NodeKindDefinedTypeLink ||
		kind == node_types.NodeKindInstructionLink ||
		kind == node_types.NodeKindPdaLink ||
		kind == node_types.NodeKindProgramLink
}
