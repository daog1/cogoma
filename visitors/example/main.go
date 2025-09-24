package main

import (
	"fmt"
	
	"github.com/daog1/cogoma/visitors"
	"github.com/daog1/cogoma/node_types"
)

func main() {
	// Create some test nodes
	prog := node_types.NewConcreteProgramNode("testProgram", "testPublicKey", "1.0.0")
	
	acc := node_types.NewConcreteAccountNode("testAccount", nil)
	
	// Demonstrate NodePath functionality
	fmt.Println("=== NodePath Examples ===")
	
	// Create a path
	path := visitors.NodePath{prog, acc}
	
	// Get the last node from the path
	lastNode := visitors.GetLastNodeFromPath(path)
	fmt.Printf("Last node in path: %s\n", lastNode.Kind())
	
	// Find a specific node in the path
	accountNode := visitors.FindFirstNodeFromPath(path, []node_types.NodeKind{node_types.NodeKindAccount})
	if accountNode != nil {
		fmt.Printf("Found account node: %s\n", accountNode.Kind())
	}
	
	// Convert path to string
	pathString := visitors.NodePathToString(path)
	fmt.Printf("Path as string: %s\n", pathString)
	
	// Demonstrate NodeStack functionality
	fmt.Println("\n=== NodeStack Examples ===")
	
	// Create a new node stack
	stack := visitors.NewNodeStack()
	
	// Push nodes onto the stack
	stack.Push(prog)
	stack.Push(acc)
	
	// Peek at the top node
	topNode := stack.Peek()
	fmt.Printf("Top node on stack: %s\n", topNode.Kind())
	
	// Pop a node from the stack
	poppedNode := stack.Pop()
	fmt.Printf("Popped node from stack: %s\n", poppedNode.Kind())
	
	// Get the current path from the stack
	stackPath := stack.GetPath()
	fmt.Printf("Stack path: %s\n", visitors.NodePathToString(stackPath))
	
	// Demonstrate LinkableDictionary functionality
	fmt.Println("\n=== LinkableDictionary Examples ===")
	
	// Create a new linkable dictionary
	ld := visitors.NewLinkableDictionary()
	
	// Record a path
	ld.RecordPath(path)
	
	// Check if the path exists
	hasPath := ld.Has(path)
	fmt.Printf("Dictionary has path: %t\n", hasPath)
	
	// Get a node from the dictionary
	node := ld.Get(path)
	if node != nil {
		fmt.Printf("Retrieved node from dictionary: %s\n", node.Kind())
	}
	
	// Demonstrate Visitor functionality
	fmt.Println("\n=== Visitor Examples ===")
	
	// Create an identity visitor
	identityVisitor := visitors.IdentityVisitor([]node_types.NodeKind{node_types.NodeKindProgram, node_types.NodeKindAccount})
	
	// Visit a node
	result := identityVisitor.Visit(prog)
	fmt.Printf("Identity visitor result: %s\n", result.Kind())
	
	// Create a void visitor
	voidVisitor := visitors.VoidVisitor()
	voidResult := voidVisitor.Visit(acc)
	fmt.Printf("Void visitor result: %v\n", voidResult)
	
	// Demonstrate Pipe functionality
	fmt.Println("\n=== Pipe Examples ===")
	
	// Use Pipe to compose functions
	result1 := visitors.Pipe3(
		5,
		func(x int) int { return x * 2 },
		func(x int) int { return x + 1 },
		func(x int) int { return x * 3 },
	)
	fmt.Printf("Pipe result: %d\n", result1)
	
	fmt.Println("\nAll examples completed successfully!")
}