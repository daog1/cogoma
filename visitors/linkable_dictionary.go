package visitors

import (
	"fmt"

	"github.com/daog1/cogoma/node_types"
)

// LinkableNode represents a node that can be linked
type LinkableNode interface {
	node_types.Node
}

// LinkableNodeKinds returns the kinds of nodes that are linkable
var LinkableNodeKinds = []node_types.NodeKind{
	node_types.NodeKindAccount,
	node_types.NodeKindDefinedType,
	node_types.NodeKindInstructionAccount,
	node_types.NodeKindInstructionArgument,
	node_types.NodeKindInstruction,
	node_types.NodeKindPda,
	node_types.NodeKindProgram,
}

// ProgramDictionary stores program-related linkable nodes
type ProgramDictionary struct {
	Accounts     map[string]NodePath
	DefinedTypes map[string]NodePath
	Instructions map[string]*InstructionDictionary
	Pdas         map[string]NodePath
	Program      NodePath
}

// InstructionDictionary stores instruction-related linkable nodes
type InstructionDictionary struct {
	Accounts    map[string]NodePath
	Arguments   map[string]NodePath
	Instruction NodePath
}

// LinkableDictionary stores linkable nodes and their paths
type LinkableDictionary struct {
	Programs map[string]*ProgramDictionary
}

// NewLinkableDictionary creates a new linkable dictionary
func NewLinkableDictionary() *LinkableDictionary {
	return &LinkableDictionary{
		Programs: make(map[string]*ProgramDictionary),
	}
}

// RecordPath records a linkable node path
func (ld *LinkableDictionary) RecordPath(linkablePath NodePath) *LinkableDictionary {
	if len(linkablePath) == 0 {
		return ld
	}

	// Get the last node in the path
	lastNode := GetLastNodeFromPath(linkablePath)

	// Check if the node is linkable
	if !ld.isLinkable(lastNode) {
		return ld
	}

	// Get or create program dictionary
	programDictionary := ld.getOrCreateProgramDictionary(linkablePath)
	if programDictionary == nil {
		return ld // Do not record nodes that are outside of a program
	}

	// Get or create instruction dictionary
	instructionDictionary := ld.getOrCreateInstructionDictionary(programDictionary, linkablePath)

	// Record the node based on its type
	// In node_types, we'll use type assertions based on the node kind
	switch lastNode.Kind() {
	case node_types.NodeKindAccount:
		// In node_types, we assume the node has a GetName() method
		if nodeWithName, ok := lastNode.(interface{ GetName() string }); ok {
			programDictionary.Accounts[nodeWithName.GetName()] = linkablePath
		}
	case node_types.NodeKindDefinedType:
		if nodeWithName, ok := lastNode.(interface{ GetName() string }); ok {
			programDictionary.DefinedTypes[nodeWithName.GetName()] = linkablePath
		}
	case node_types.NodeKindPda:
		if nodeWithName, ok := lastNode.(interface{ GetName() string }); ok {
			programDictionary.Pdas[nodeWithName.GetName()] = linkablePath
		}
	case node_types.NodeKindInstructionAccount:
		if instructionDictionary != nil {
			if nodeWithName, ok := lastNode.(interface{ GetName() string }); ok {
				instructionDictionary.Accounts[nodeWithName.GetName()] = linkablePath
			}
		}
	case node_types.NodeKindInstructionArgument:
		if instructionDictionary != nil {
			if nodeWithName, ok := lastNode.(interface{ GetName() string }); ok {
				instructionDictionary.Arguments[nodeWithName.GetName()] = linkablePath
			}
		}
	}

	return ld
}

// GetPathOrThrow gets a linkable node path or throws an error
func (ld *LinkableDictionary) GetPathOrThrow(linkPath NodePath) (NodePath, error) {
	linkablePath, err := ld.GetPath(linkPath)
	if err != nil {
		return nil, err
	}

	if linkablePath == nil {
		if len(linkPath) == 0 {
			return nil, fmt.Errorf("empty link path")
		}

		linkNode := GetLastNodeFromPath(linkPath)
		return nil, fmt.Errorf("linked node not found for %s", linkNode.Kind())
	}

	return linkablePath, nil
}

// GetPath gets a linkable node path
func (ld *LinkableDictionary) GetPath(linkPath NodePath) (NodePath, error) {
	if len(linkPath) == 0 {
		return nil, nil
	}

	// Get the last node in the path (the link node)
	linkNode := GetLastNodeFromPath(linkPath)

	// Get program dictionary
	programDictionary := ld.getProgramDictionary(linkPath)
	if programDictionary == nil {
		return nil, nil
	}

	// Get instruction dictionary
	instructionDictionary := ld.getInstructionDictionary(programDictionary, linkPath)

	// Look up the path based on the link node type
	switch linkNode.Kind() {
	case node_types.NodeKindAccountLink:
		// In node_types, we'll assume link nodes have a GetName() method
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			if path, exists := programDictionary.Accounts[nodeWithName.GetName()]; exists {
				// Return a copy of the path
				pathCopy := make(NodePath, len(path))
				copy(pathCopy, path)
				return pathCopy, nil
			}
		}
	case node_types.NodeKindDefinedTypeLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			if path, exists := programDictionary.DefinedTypes[nodeWithName.GetName()]; exists {
				// Return a copy of the path
				pathCopy := make(NodePath, len(path))
				copy(pathCopy, path)
				return pathCopy, nil
			}
		}
	case node_types.NodeKindInstructionAccountLink:
		if instructionDictionary != nil {
			if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
				if path, exists := instructionDictionary.Accounts[nodeWithName.GetName()]; exists {
					// Return a copy of the path
					pathCopy := make(NodePath, len(path))
					copy(pathCopy, path)
					return pathCopy, nil
				}
			}
		}
	case node_types.NodeKindInstructionArgumentLink:
		if instructionDictionary != nil {
			if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
				if path, exists := instructionDictionary.Arguments[nodeWithName.GetName()]; exists {
					// Return a copy of the path
					pathCopy := make(NodePath, len(path))
					copy(pathCopy, path)
					return pathCopy, nil
				}
			}
		}
	case node_types.NodeKindInstructionLink:
		if instructionDictionary != nil {
			// Return a copy of the path
			pathCopy := make(NodePath, len(instructionDictionary.Instruction))
			copy(pathCopy, instructionDictionary.Instruction)
			return pathCopy, nil
		}
	case node_types.NodeKindPdaLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			if path, exists := programDictionary.Pdas[nodeWithName.GetName()]; exists {
				// Return a copy of the path
				pathCopy := make(NodePath, len(path))
				copy(pathCopy, path)
				return pathCopy, nil
			}
		}
	case node_types.NodeKindProgramLink:
		// Return a copy of the path
		pathCopy := make(NodePath, len(programDictionary.Program))
		copy(pathCopy, programDictionary.Program)
		return pathCopy, nil
	default:
	}

	return nil, nil
}

// GetOrThrow gets a linkable node or throws an error
func (ld *LinkableDictionary) GetOrThrow(linkPath NodePath) (LinkableNode, error) {
	path, err := ld.GetPathOrThrow(linkPath)
	if err != nil {
		return nil, err
	}

	return GetLastNodeFromPath(path).(LinkableNode), nil
}

// Get gets a linkable node
func (ld *LinkableDictionary) Get(linkPath NodePath) LinkableNode {
	path, err := ld.GetPath(linkPath)
	if err != nil || path == nil {
		return nil
	}

	return GetLastNodeFromPath(path).(LinkableNode)
}

// Has checks if a link exists
func (ld *LinkableDictionary) Has(linkPath NodePath) bool {
	if len(linkPath) == 0 {
		return false
	}

	// Get the last node in the path (the link node)
	linkNode := GetLastNodeFromPath(linkPath)

	// Get program dictionary
	programDictionary := ld.getProgramDictionary(linkPath)
	if programDictionary == nil {
		return false
	}

	// Get instruction dictionary
	instructionDictionary := ld.getInstructionDictionary(programDictionary, linkPath)

	// Check if the link exists based on the link node type
	switch linkNode.Kind() {
	case node_types.NodeKindAccountLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			_, exists := programDictionary.Accounts[nodeWithName.GetName()]
			return exists
		}
	case node_types.NodeKindDefinedTypeLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			_, exists := programDictionary.DefinedTypes[nodeWithName.GetName()]
			return exists
		}
	case node_types.NodeKindInstructionAccountLink:
		if instructionDictionary != nil {
			if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
				_, exists := instructionDictionary.Accounts[nodeWithName.GetName()]
				return exists
			}
		}
	case node_types.NodeKindInstructionArgumentLink:
		if instructionDictionary != nil {
			if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
				_, exists := instructionDictionary.Arguments[nodeWithName.GetName()]
				return exists
			}
		}
	case node_types.NodeKindInstructionLink:
		// For instruction links, we need to get the name from the link node
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			_, exists := programDictionary.Instructions[nodeWithName.GetName()]
			return exists
		}
	case node_types.NodeKindPdaLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			_, exists := programDictionary.Pdas[nodeWithName.GetName()]
			return exists
		}
	case node_types.NodeKindProgramLink:
		return true
	}

	return false
}

// isLinkable checks if a node is linkable
func (ld *LinkableDictionary) isLinkable(node node_types.Node) bool {
	for _, kind := range LinkableNodeKinds {
		if node.Kind() == kind {
			return true
		}
	}
	return false
}

// getOrCreateProgramDictionary gets or creates a program dictionary
func (ld *LinkableDictionary) getOrCreateProgramDictionary(linkablePath NodePath) *ProgramDictionary {
	// Get the last node in the path
	lastNode := GetLastNodeFromPath(linkablePath)

	// Try to find the program node
	var programNode node_types.ProgramNode
	if lastNode.Kind() == node_types.NodeKindProgram {
		if pn, ok := lastNode.(node_types.ProgramNode); ok {
			programNode = pn
		}
	} else {
		programNode = FindProgramNodeFromPath(linkablePath)
	}

	if programNode == nil {
		return nil
	}

	// Get or create program dictionary
	programDictionary, exists := ld.Programs[programNode.GetName()]
	if !exists {
		programDictionary = &ProgramDictionary{
			Accounts:     make(map[string]NodePath),
			DefinedTypes: make(map[string]NodePath),
			Instructions: make(map[string]*InstructionDictionary),
			Pdas:         make(map[string]NodePath),
			Program:      GetNodePathUntilLastNode(linkablePath, []node_types.NodeKind{node_types.NodeKindProgram}),
		}
		ld.Programs[programNode.GetName()] = programDictionary
	}

	return programDictionary
}

// getOrCreateInstructionDictionary gets or creates an instruction dictionary
func (ld *LinkableDictionary) getOrCreateInstructionDictionary(
	programDictionary *ProgramDictionary,
	linkablePath NodePath,
) *InstructionDictionary {
	// Get the last node in the path
	lastNode := GetLastNodeFromPath(linkablePath)

	// Try to find the instruction node
	var instructionNode node_types.InstructionNode
	if lastNode.Kind() == node_types.NodeKindInstruction {
		if in, ok := lastNode.(node_types.InstructionNode); ok {
			instructionNode = in
		}
	} else {
		instructionNode = FindInstructionNodeFromPath(linkablePath)
	}

	if instructionNode == nil {
		return nil
	}

	// Get or create instruction dictionary
	instructionDictionary, exists := programDictionary.Instructions[instructionNode.GetName()]
	if !exists {
		instructionDictionary = &InstructionDictionary{
			Accounts:    make(map[string]NodePath),
			Arguments:   make(map[string]NodePath),
			Instruction: GetNodePathUntilLastNode(linkablePath, []node_types.NodeKind{node_types.NodeKindInstruction}),
		}
		programDictionary.Instructions[instructionNode.GetName()] = instructionDictionary
	}

	return instructionDictionary
}

// getProgramDictionary gets a program dictionary
func (ld *LinkableDictionary) getProgramDictionary(linkPath NodePath) *ProgramDictionary {
	// Get the last node in the path
	linkNode := GetLastNodeFromPath(linkPath)

	// Try to get the program name
	var programName string
	switch linkNode.Kind() {
	case node_types.NodeKindProgramLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			programName = nodeWithName.GetName()
		}
	case node_types.NodeKindAccountLink:
		// In node_types, we'll assume link nodes have Program field
		if linkWithProgram, ok := linkNode.(interface{ GetProgram() node_types.Node }); ok {
			if programNode := linkWithProgram.GetProgram(); programNode != nil {
				if nodeWithName, ok := programNode.(interface{ GetName() string }); ok {
					programName = nodeWithName.GetName()
				}
			}
		}
	case node_types.NodeKindDefinedTypeLink:
		if definedTypeLink, ok := linkNode.(*node_types.DefinedTypeLinkNode); ok {
			if programNode := definedTypeLink.GetProgram(); programNode != nil {
				programName = programNode.GetName()
			}
		}
	case node_types.NodeKindInstructionLink:
		if linkWithProgram, ok := linkNode.(interface{ GetProgram() node_types.Node }); ok {
			if programNode := linkWithProgram.GetProgram(); programNode != nil {
				if nodeWithName, ok := programNode.(interface{ GetName() string }); ok {
					programName = nodeWithName.GetName()
				}
			}
		}
	case node_types.NodeKindPdaLink:
		if linkWithProgram, ok := linkNode.(interface{ GetProgram() node_types.Node }); ok {
			if programNode := linkWithProgram.GetProgram(); programNode != nil {
				if nodeWithName, ok := programNode.(interface{ GetName() string }); ok {
					programName = nodeWithName.GetName()
				}
			}
		}
	case node_types.NodeKindInstructionAccountLink:
		if linkWithInstruction, ok := linkNode.(interface{ Instruction() node_types.Node }); ok {
			if instructionNode := linkWithInstruction.Instruction(); instructionNode != nil {
				if linkWithProgram, ok := instructionNode.(interface{ GetProgram() node_types.Node }); ok {
					if programNode := linkWithProgram.GetProgram(); programNode != nil {
						if nodeWithName, ok := programNode.(interface{ GetName() string }); ok {
							programName = nodeWithName.GetName()
						}
					}
				}
			}
		}
	case node_types.NodeKindInstructionArgumentLink:
		if linkWithInstruction, ok := linkNode.(interface{ Instruction() node_types.Node }); ok {
			if instructionNode := linkWithInstruction.Instruction(); instructionNode != nil {
				if linkWithProgram, ok := instructionNode.(interface{ GetProgram() node_types.Node }); ok {
					if programNode := linkWithProgram.GetProgram(); programNode != nil {
						if nodeWithName, ok := programNode.(interface{ GetName() string }); ok {
							programName = nodeWithName.GetName()
						}
					}
				}
			}
		}
	}

	// If we couldn't get the program name from the link node, try to find it from the path
	if programName == "" {
		programNode := FindProgramNodeFromPath(linkPath)
		if programNode != nil {
			programName = programNode.GetName()
		}
	}

	// Return the program dictionary if it exists
	if programName != "" {
		return ld.Programs[programName]
	}

	return nil
}

// getInstructionDictionary gets an instruction dictionary
func (ld *LinkableDictionary) getInstructionDictionary(
	programDictionary *ProgramDictionary,
	linkPath NodePath,
) *InstructionDictionary {
	// Get the last node in the path
	linkNode := GetLastNodeFromPath(linkPath)

	// Try to get the instruction name
	var instructionName string
	switch linkNode.Kind() {
	case node_types.NodeKindInstructionLink:
		if nodeWithName, ok := linkNode.(interface{ GetName() string }); ok {
			instructionName = nodeWithName.GetName()
		}
	case node_types.NodeKindInstructionAccountLink:
		if linkWithInstruction, ok := linkNode.(interface{ Instruction() node_types.Node }); ok {
			if instructionNode := linkWithInstruction.Instruction(); instructionNode != nil {
				if nodeWithName, ok := instructionNode.(interface{ GetName() string }); ok {
					instructionName = nodeWithName.GetName()
				}
			}
		}
	case node_types.NodeKindInstructionArgumentLink:
		if linkWithInstruction, ok := linkNode.(interface{ Instruction() node_types.Node }); ok {
			if instructionNode := linkWithInstruction.Instruction(); instructionNode != nil {
				if nodeWithName, ok := instructionNode.(interface{ GetName() string }); ok {
					instructionName = nodeWithName.GetName()
				}
			}
		}
	}

	// If we couldn't get the instruction name from the link node, try to find it from the path
	if instructionName == "" {
		instructionNode := FindInstructionNodeFromPath(linkPath)
		if instructionNode != nil {
			instructionName = instructionNode.GetName()
		}
	}

	// Return the instruction dictionary if it exists
	if instructionName != "" {
		return programDictionary.Instructions[instructionName]
	}

	return nil
}

// ResolveTargetPath resolves a target path using linkables
func (ld *LinkableDictionary) ResolveTargetPath(path []node_types.Node) ([]node_types.Node, error) {
	// This is a placeholder implementation
	// In a real implementation, this would resolve links in the path using the linkables dictionary
	//return path, nil
	if len(path) == 0 {
		return path, nil
	}

	// Check if the last node in the path is a link node
	lastNode := path[len(path)-1]

	// Check if this is a link node that needs to be resolved
	if isLinkNode(lastNode) {
		// Try to resolve the link using the linkable dictionary
		resolvedPath, err := ld.GetPath(path)
		if err != nil {
			return nil, err
		}

		// If we found a resolved path, return it
		if resolvedPath != nil {
			return resolvedPath, nil
		}

		// If we couldn't resolve the link, return an error
		return nil, fmt.Errorf("failed to resolve link for node %s", lastNode.Kind())
	}

	// If the last node is not a link node, return the path as-is
	return path, nil
}
