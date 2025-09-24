package visitors

import (
	"github.com/daog1/cogoma/node_types"
)

// NodeStack represents a stack of nodes
type NodeStack struct {
	stack [][]node_types.Node
}

// NewNodeStack creates a new node stack
func NewNodeStack() *NodeStack {
	return &NodeStack{
		stack: make([][]node_types.Node, 1),
	}
}

// NewNodeStackWithPaths creates a new node stack with initial paths
func NewNodeStackWithPaths(paths ...[]node_types.Node) *NodeStack {
	if len(paths) == 0 {
		return NewNodeStack()
	}
	
	stack := make([][]node_types.Node, len(paths))
	copy(stack, paths)
	return &NodeStack{
		stack: stack,
	}
}

// Push pushes a node onto the current path
func (ns *NodeStack) Push(node node_types.Node) {
	currentPath := &ns.stack[len(ns.stack)-1]
	*currentPath = append(*currentPath, node)
}

// Pop pops a node from the current path
func (ns *NodeStack) Pop() node_types.Node {
	currentPath := &ns.stack[len(ns.stack)-1]
	if len(*currentPath) == 0 {
		return nil
	}
	
	node := (*currentPath)[len(*currentPath)-1]
	*currentPath = (*currentPath)[:len(*currentPath)-1]
	return node
}

// Peek returns the top node on the current path without removing it
func (ns *NodeStack) Peek() node_types.Node {
	currentPath := ns.stack[len(ns.stack)-1]
	if len(currentPath) == 0 {
		return nil
	}
	
	return currentPath[len(currentPath)-1]
}

// IsEmpty returns true if the current path is empty
func (ns *NodeStack) IsEmpty() bool {
	currentPath := ns.stack[len(ns.stack)-1]
	return len(currentPath) == 0
}

// PushPath pushes a new path onto the stack
func (ns *NodeStack) PushPath(newPath []node_types.Node) {
	pathCopy := make([]node_types.Node, len(newPath))
	copy(pathCopy, newPath)
	ns.stack = append(ns.stack, pathCopy)
}

// PopPath pops the current path from the stack
func (ns *NodeStack) PopPath() ([]node_types.Node, error) {
	if len(ns.stack) <= 1 {
		return nil, &NodeStackError{"Cannot remove last path in node stack"}
	}
	
	path := ns.stack[len(ns.stack)-1]
	ns.stack = ns.stack[:len(ns.stack)-1]
	
	// Return a copy of the path
	pathCopy := make([]node_types.Node, len(path))
	copy(pathCopy, path)
	return pathCopy, nil
}

// GetPath returns the current path in the stack
func (ns *NodeStack) GetPath() NodePath {
	currentPath := ns.stack[len(ns.stack)-1]
	
	// Return a copy of the path
	pathCopy := make(NodePath, len(currentPath))
	copy(pathCopy, currentPath)
	return pathCopy
}

// GetPathWithKind returns the current path in the stack and asserts it has a specific kind
func GetPathWithKind[T node_types.Node](ns *NodeStack, kind []node_types.NodeKind) ([]T, error) {
	currentPath := ns.stack[len(ns.stack)-1]
	
	// Check if the last node in the path has the specified kind
	if len(currentPath) > 0 {
		lastNode := currentPath[len(currentPath)-1]
		found := false
		for _, k := range kind {
			if lastNode.Kind() == k {
				found = true
				break
			}
		}
		if !found {
			return nil, &NodeStackError{"Path does not have the specified kind"}
		}
	}
	
	// Convert to the specified type
	result := make([]T, len(currentPath))
	for i, node := range currentPath {
		convertedNode, ok := node.(T)
		if !ok {
			return nil, &NodeStackError{"Failed to convert node to specified type"}
		}
		result[i] = convertedNode
	}
	
	return result, nil
}

// Clone creates a copy of the node stack
func (ns *NodeStack) Clone() *NodeStack {
	clone := &NodeStack{
		stack: make([][]node_types.Node, len(ns.stack)),
	}
	
	for i, path := range ns.stack {
		clone.stack[i] = make([]node_types.Node, len(path))
		copy(clone.stack[i], path)
	}
	
	return clone
}

// ToString returns a string representation of the current path
func (ns *NodeStack) ToString() string {
	return NodePathToString(ns.GetPath())
}

// NodeStackError represents an error related to node stack operations
type NodeStackError struct {
	message string
}

func (e *NodeStackError) Error() string {
	return e.message
}