package main

import (
	"fmt"
	"os"

	"github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/nodes_from_anchor"
)

func main() {
	fmt.Println("Nodes from Anchor - Example Usage")
	fmt.Println("================================")

	// Example 1: Convert a simple Anchor v0.1 IDL
	fmt.Println("\n1. Converting Anchor v0.1 IDL:")
	v01IDL := []byte(`{
		"version": "0.1.0",
		"name": "example_program",
		"instructions": [
			{
				"name": "initialize",
				"accounts": [],
				"args": [
					{
						"name": "value",
						"type": "u64"
					}
				]
			}
		],
		"metadata": {
			"name": "example_program",
			"version": "0.1.0",
			"spec": "0.1.0"
		},
		"address": "example1234567890123456789012345678901234567890"
	}`)

	rootNode, err := nodesfromanchor.RootNodeFromAnchor(v01IDL)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Root node standard: %s\n", rootNode.Standard)
	fmt.Printf("Root node version: %s\n", rootNode.Version)

	programNode := rootNode.Program
	if programNode != nil {
		// Type assert to access program-specific methods
		if nameMethod, ok := programNode.(interface{ GetName() string }); ok {
			fmt.Printf("Program name: %s\n", nameMethod.GetName())
		}

		if publicKeyMethod, ok := programNode.(interface{ GetPublicKey() string }); ok {
			fmt.Printf("Program public key: %s\n", publicKeyMethod.GetPublicKey())
		}

		// Note: We can't directly access GetVersion() due to type conflicts
		// Just print the rootNode.Version which should be the same
		fmt.Printf("Program version: %s\n", rootNode.Version)

		// Try to access instructions if available
		if instructionsMethod, ok := programNode.(interface {
			GetInstructions() []node_types.InstructionNode
		}); ok {
			instructions := instructionsMethod.GetInstructions()
			fmt.Printf("Number of instructions: %d\n", len(instructions))
		}
	}

	// Example 2: Convert a simple Anchor v0.0 IDL
	fmt.Println("\n2. Converting Anchor v0.0 IDL:")
	v00IDL := []byte(`{
		"version": "0.0.0",
		"name": "simple_program",
		"instructions": [
			{
				"name": "do_something",
				"accounts": [],
				"args": [
					{
						"name": "data",
						"type": "string"
					}
				]
			}
		],
		"metadata": {
			"name": "simple_program",
			"version": "0.0.0",
			"address": "simple1234567890123456789012345678901234567890"
		}
	}`)

	rootNode, err = nodesfromanchor.RootNodeFromAnchor(v00IDL)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Root node standard: %s\n", rootNode.Standard)
	fmt.Printf("Root node version: %s\n", rootNode.Version)

	programNode = rootNode.Program
	if programNode != nil {
		// Type assert to access program-specific methods
		if nameMethod, ok := programNode.(interface{ GetName() string }); ok {
			fmt.Printf("Program name: %s\n", nameMethod.GetName())
		}

		// Note: We can't directly access GetVersion() due to type conflicts
		// Just print the rootNode.Version which should be the same
		fmt.Printf("Program version: %s\n", rootNode.Version)

		// Try to access instructions if available
		if instructionsMethod, ok := programNode.(interface {
			GetInstructions() []node_types.InstructionNode
		}); ok {
			instructions := instructionsMethod.GetInstructions()
			fmt.Printf("Number of instructions: %d\n", len(instructions))
		}
	}

	// Example 3: Convert from file (if available)
	fmt.Println("\n3. Converting from file:")
	// Try to read a real IDL file if it exists
	if idlData, err := os.ReadFile("../idls/token2022.json"); err == nil {
		fmt.Println("Found token2022.json, converting...")
		rootNode, err = nodesfromanchor.RootNodeFromAnchor(idlData)
		if err != nil {
			fmt.Printf("Error converting token2022.json: %v\n", err)
		} else {
			fmt.Printf("Successfully converted token2022.json\n")
			fmt.Printf("Root node standard: %s\n", rootNode.Standard)
			fmt.Printf("Root node version: %s\n", rootNode.Version)

			programNode = rootNode.Program
			if programNode != nil {
				if nameMethod, ok := programNode.(interface{ GetName() string }); ok {
					fmt.Printf("Program name: %s\n", nameMethod.GetName())
				}

				// Try to access instructions if available
				if instructionsMethod, ok := programNode.(interface {
					GetInstructions() []node_types.InstructionNode
				}); ok {
					instructions := instructionsMethod.GetInstructions()
					fmt.Printf("Number of instructions: %d\n", len(instructions))
				}
			}
		}
	} else {
		fmt.Println("token2022.json not found, skipping file conversion example")
	}
}
