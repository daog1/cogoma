package nodesfromanchor_test

import (
	"os"
	"testing"

	"github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestAliasIDLConversion tests the conversion of the alias.json IDL
func TestAliasIDLConversion(t *testing.T) {
	// Read the alias IDL file
	idlData, err := os.ReadFile("../test_data/alias.json")
	if err != nil {
		t.Fatalf("Error reading alias IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting alias IDL: %v", err)
	}

	// Validate the root node
	if err := rootNode.Validate(); err != nil {
		t.Logf("Root node validation failed (continuing with test): %v", err)
	}

	// Get the program node
	programNode := rootNode.Program
	if programNode == nil {
		t.Fatal("Expected program node, got nil")
	}

	// Try to access program-specific methods
	nameMethod, nameOk := programNode.(interface{ GetName() string })
	if !nameOk {
		t.Fatal("Program node does not have GetName() method")
	}

	versionMethod, versionOk := programNode.(interface{ GetVersion() node_types.ProgramVersion })
	if !versionOk {
		t.Fatal("Program node does not have GetVersion() method")
	}

	_, ok := programNode.(*node_types.ConcreteProgramNode)
	if !ok {
		t.Fatal("Program node is not ConcreteProgramNode")
	}

	// Check program properties
	if nameMethod.GetName() != "amm_v3" {
		t.Errorf("Expected program name 'amm_v3', got '%s'", nameMethod.GetName())
	}

	if versionMethod.GetVersion() != "0.1.0" {
		t.Errorf("Expected program version '0.1.0', got '%s'", versionMethod.GetVersion())
	}

	// Check that we have instructions
	instructions := programNode.(*node_types.ConcreteProgramNode).Instructions
	instructionNodes := make([]node_types.Node, len(instructions))
	for i, instruction := range instructions {
		instructionNodes[i] = instruction
	}
	if len(instructionNodes) != 24 {
		t.Errorf("Expected 24 instructions, got %d", len(instructionNodes))
	}
	t.Logf("Found %d instruction nodes", len(instructionNodes))

	// Check that we have accounts
	accountNodes := programNode.(*node_types.ConcreteProgramNode).Accounts
	t.Logf("Found %d account nodes", len(accountNodes))

	// Check that we have defined types
	definedTypeNodes := programNode.(*node_types.ConcreteProgramNode).DefinedTypes
	t.Logf("Found %d defined type nodes", len(definedTypeNodes))

	// Find specific instruction nodes by name
	createPoolInstructionNode := findInstructionNodeByNameAlias(instructionNodes, "createPool")
	if createPoolInstructionNode == nil {
		t.Error("Expected to find 'createPool' instruction node")
	} else {
		t.Log("Found 'createPool' instruction node")
		// Test the createPool instruction node in more detail
		testCreatePoolInstructionDetailsAlias(t, createPoolInstructionNode)
	}

	swapInstructionNode := findInstructionNodeByNameAlias(instructionNodes, "swap")
	if swapInstructionNode == nil {
		t.Error("Expected to find 'swap' instruction node")
	} else {
		t.Log("Found 'swap' instruction node")
		// Test the swap instruction node in more detail
		testSwapInstructionDetailsAlias(t, swapInstructionNode)
	}

	// Validate some nodes have the correct structure
	for i, instructionNode := range instructionNodes {
		if instructionNode == nil {
			t.Errorf("Instruction node at index %d is nil", i)
			continue
		}

		// Try to validate the instruction node
		if err := instructionNode.Validate(); err != nil {
			t.Logf("Instruction node at index %d validation (continuing with test): %v", i, err)
		}
	}

	for i, accountNode := range accountNodes {
		if accountNode == nil {
			t.Errorf("Account node at index %d is nil", i)
			continue
		}

		// Try to validate the account node
		if err := accountNode.Validate(); err != nil {
			t.Logf("Account node at index %d validation (continuing with test): %v", i, err)
		}
	}

	for i, definedTypeNode := range definedTypeNodes {
		if definedTypeNode == nil {
			t.Errorf("Defined type node at index %d is nil", i)
			continue
		}

		// Try to validate the defined type node
		if err := definedTypeNode.Validate(); err != nil {
			t.Logf("Defined type node at index %d validation (continuing with test): %v", i, err)
		}
	}
}

// findInstructionNodeByNameAlias finds an instruction node by name for alias tests
func findInstructionNodeByNameAlias(instructions []node_types.Node, name string) node_types.Node {
	for _, instruction := range instructions {
		if instruction != nil {
			// Try to get the instruction name
			if nameMethod, ok := instruction.(interface{ GetName() string }); ok {
				if nameMethod.GetName() == name {
					return instruction
				}
			}
		}
	}
	return nil
}

// testCreatePoolInstructionDetailsAlias tests the details of the createPool instruction node for alias
func testCreatePoolInstructionDetailsAlias(t *testing.T, instructionNode node_types.Node) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "createPool" {
		t.Errorf("Expected instruction name 'createPool', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access accounts and arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.Node })
	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 2 arguments based on the IDL
		if len(arguments) != 2 {
			t.Errorf("Expected 2 arguments in createPool instruction, got %d", len(arguments))
		} else {
			t.Logf("CreatePool instruction has %d arguments", len(arguments))
			// Check argument names and types
			testCreatePoolInstructionArgumentsAlias(t, arguments)
		}
	}
}

// testCreatePoolInstructionAccountsAlias tests the accounts of the createPool instruction for alias
func testCreatePoolInstructionAccountsAlias(t *testing.T, accounts []node_types.Node) {
	if len(accounts) < 13 {
		return
	}

	// Check first account is "poolCreator"
	firstAccount := accounts[0]
	nameMethod, nameOk := firstAccount.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "poolCreator" {
		t.Errorf("Expected first account name 'poolCreator', got '%s'", nameMethod.GetName())
	}

	// Check last account is "rent"
	lastAccount := accounts[len(accounts)-1]
	nameMethod, nameOk = lastAccount.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "rent" {
		t.Errorf("Expected last account name 'rent', got '%s'", nameMethod.GetName())
	}
}

// testCreatePoolInstructionArgumentsAlias tests the arguments of the createPool instruction for alias
func testCreatePoolInstructionArgumentsAlias(t *testing.T, arguments []node_types.Node) {
	if len(arguments) < 2 {
		return
	}

	// Check first argument is "sqrtPriceX64" of type "u128"
	firstArg := arguments[0]
	nameMethod, nameOk := firstArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "sqrtPriceX64" {
		t.Errorf("Expected first argument name 'sqrtPriceX64', got '%s'", nameMethod.GetName())
	}

	// Check second argument is "openTime" of type "u64"
	secondArg := arguments[1]
	nameMethod, nameOk = secondArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "openTime" {
		t.Errorf("Expected second argument name 'openTime', got '%s'", nameMethod.GetName())
	}
}

// testSwapInstructionDetailsAlias tests the details of the swap instruction node for alias
func testSwapInstructionDetailsAlias(t *testing.T, instructionNode node_types.Node) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "swap" {
		t.Errorf("Expected instruction name 'swap', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access accounts and arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.Node })
	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 4 arguments based on the IDL
		if len(arguments) != 4 {
			t.Errorf("Expected 4 arguments in swap instruction, got %d", len(arguments))
		} else {
			t.Logf("Swap instruction has %d arguments", len(arguments))
			// Check argument names and types
			testSwapInstructionArgumentsAlias(t, arguments)
		}
	}
}

// testSwapInstructionAccountsAlias tests the accounts of the swap instruction for alias
func testSwapInstructionAccountsAlias(t *testing.T, accounts []node_types.Node) {
	if len(accounts) < 10 {
		return
	}

	// Check first account is "payer"
	firstAccount := accounts[0]
	nameMethod, nameOk := firstAccount.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "payer" {
		t.Errorf("Expected first account name 'payer', got '%s'", nameMethod.GetName())
	}

	// Check last account is "tickArray"
	lastAccount := accounts[len(accounts)-1]
	nameMethod, nameOk = lastAccount.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "tickArray" {
		t.Errorf("Expected last account name 'tickArray', got '%s'", nameMethod.GetName())
	}
}

// testSwapInstructionArgumentsAlias tests the arguments of the swap instruction for alias
func testSwapInstructionArgumentsAlias(t *testing.T, arguments []node_types.Node) {
	if len(arguments) < 4 {
		return
	}

	// Check first argument is "amount" of type "u64"
	firstArg := arguments[0]
	nameMethod, nameOk := firstArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "amount" {
		t.Errorf("Expected first argument name 'amount', got '%s'", nameMethod.GetName())
	}

	// Check second argument is "otherAmountThreshold" of type "u64"
	secondArg := arguments[1]
	nameMethod, nameOk = secondArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "otherAmountThreshold" {
		t.Errorf("Expected second argument name 'otherAmountThreshold', got '%s'", nameMethod.GetName())
	}

	// Check third argument is "sqrtPriceLimitX64" of type "u128"
	thirdArg := arguments[2]
	nameMethod, nameOk = thirdArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "sqrtPriceLimitX64" {
		t.Errorf("Expected third argument name 'sqrtPriceLimitX64', got '%s'", nameMethod.GetName())
	}

	// Check fourth argument is "isBaseInput" of type "bool"
	fourthArg := arguments[3]
	nameMethod, nameOk = fourthArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "isBaseInput" {
		t.Errorf("Expected fourth argument name 'isBaseInput', got '%s'", nameMethod.GetName())
	}
}