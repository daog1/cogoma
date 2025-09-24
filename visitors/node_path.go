package visitors

import (
	"github.com/daog1/cogoma/node_types"
)

// NodePath represents a path of nodes
type NodePath []node_types.Node

// GetLastNodeFromPath returns the last node from a path
func GetLastNodeFromPath(path NodePath) node_types.Node {
	if len(path) == 0 {
		return nil
	}
	return path[len(path)-1]
}

// FindFirstNodeFromPath finds the first node of a specific kind from a path
func FindFirstNodeFromPath(path NodePath, kinds []node_types.NodeKind) node_types.Node {
	for _, node := range path {
		for _, kind := range kinds {
			if node.Kind() == kind {
				return node
			}
		}
	}
	return nil
}

// FindLastNodeFromPath finds the last node of a specific kind from a path
func FindLastNodeFromPath(path NodePath, kinds []node_types.NodeKind) node_types.Node {
	for i := len(path) - 1; i >= 0; i-- {
		node := path[i]
		for _, kind := range kinds {
			if node.Kind() == kind {
				return node
			}
		}
	}
	return nil
}

// FindProgramNodeFromPath finds the program node from a path
func FindProgramNodeFromPath(path NodePath) node_types.ProgramNode {
	node := FindLastNodeFromPath(path, []node_types.NodeKind{node_types.NodeKindProgram})
	if node != nil {
		// Type assert to ProgramNode
		if programNode, ok := node.(node_types.ProgramNode); ok {
			return programNode
		}
	}
	return nil
}

// FindInstructionNodeFromPath finds the instruction node from a path
func FindInstructionNodeFromPath(path NodePath) node_types.InstructionNode {
	node := FindLastNodeFromPath(path, []node_types.NodeKind{node_types.NodeKindInstruction})
	if node != nil {
		// Type assert to InstructionNode
		if instructionNode, ok := node.(node_types.InstructionNode); ok {
			return instructionNode
		}
	}
	return nil
}

// GetNodePathUntilLastNode returns the path until the last node of a specific kind
func GetNodePathUntilLastNode(path NodePath, kinds []node_types.NodeKind) NodePath {
	lastIndex := -1
	for i := len(path) - 1; i >= 0; i-- {
		node := path[i]
		for _, kind := range kinds {
			if node.Kind() == kind {
				lastIndex = i
				break
			}
		}
		if lastIndex != -1 {
			break
		}
	}
	
	if lastIndex == -1 {
		return nil
	}
	
	result := make(NodePath, lastIndex+1)
	copy(result, path[:lastIndex+1])
	return result
}

// IsFilledNodePath checks if a path is filled (not nil and not empty)
func IsFilledNodePath(path NodePath) bool {
	return path != nil && len(path) > 0
}

// NodePathToStringArray converts a node path to a string array representation
func NodePathToStringArray(path NodePath) []string {
	if !IsFilledNodePath(path) {
		return []string{}
	}
	
	result := make([]string, len(path))
	for i, node := range path {
		// In node_types, we'll use the GetName() method if available
		switch n := node.(type) {
		case interface{ GetName() string }:
			result[i] = "[" + string(node.Kind()) + "]" + n.GetName()
		default:
			result[i] = "[" + string(node.Kind()) + "]"
		}
	}
	return result
}

// NodePathToString converts a node path to a string representation
func NodePathToString(path NodePath) string {
	stringArray := NodePathToStringArray(path)
	result := ""
	for i, s := range stringArray {
		if i > 0 {
			result += " > "
		}
		result += s
	}
	return result
}