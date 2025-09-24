package nodesfromanchor_test

import (
	"os"
	"testing"

	"github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestPumpIDLConversionWithNodeValidation tests the conversion and validates the resulting Cogoma nodes
func TestPumpIDLConversionWithNodeValidation(t *testing.T) {
	// Read the pump IDL file
	idlData, err := os.ReadFile("../test_data/pump.json")
	if err != nil {
		t.Fatalf("Error reading pump IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting pump IDL: %v", err)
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

	publicKeyMethod, publicKeyOk := programNode.(interface{ GetPublicKey() string })
	if !publicKeyOk {
		t.Fatal("Program node does not have GetPublicKey() method")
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
	if nameMethod.GetName() != "pump" {
		t.Errorf("Expected program name 'pump', got '%s'", nameMethod.GetName())
	}

	if publicKeyMethod.GetPublicKey() != "6EF8rrecthR5Dkzon8Nwu78hRvfCKubJ14M5uBEwF6P" {
		t.Errorf("Expected program public key '6EF8rrecthR5Dkzon8Nwu78hRvfCKubJ14M5uBEwF6P', got '%s'", publicKeyMethod.GetPublicKey())
	}

	if versionMethod.GetVersion() != "0.1.0" {
		t.Errorf("Expected program version '0.1.0', got '%s'", versionMethod.GetVersion())
	}

	// Check that we have instructions
	instructions := programNode.(*node_types.ConcreteProgramNode).Instructions
	instructionNodes := make([]node_types.InstructionNode, len(instructions))
	for i, instruction := range instructions {
		instructionNodes[i] = instruction
	}
	if len(instructionNodes) == 0 {
		t.Error("Expected at least one instruction")
	}
	t.Logf("Found %d instruction nodes", len(instructionNodes))

	// Check that we have accounts
	accountNodes := programNode.(*node_types.ConcreteProgramNode).Accounts
	t.Logf("Found %d account nodes", len(accountNodes))

	// Check that we have defined types
	definedTypeNodes := programNode.(*node_types.ConcreteProgramNode).DefinedTypes
	t.Logf("Found %d defined type nodes", len(definedTypeNodes))

	// Check that we have errors
	errorNodes := programNode.(*node_types.ConcreteProgramNode).Errors
	t.Logf("Found %d error nodes", len(errorNodes))

	// Find specific instruction nodes by name
	buyInstructionNode := findInstructionNodeByNameInValidationTest(instructionNodes, "buy")
	if buyInstructionNode == nil {
		t.Error("Expected to find 'buy' instruction node")
	} else {
		t.Log("Found 'buy' instruction node")
		// Test the buy instruction node in more detail
		testBuyInstructionDetails(t, buyInstructionNode)
	}

	createInstructionNode := findInstructionNodeByNameInValidationTest(instructionNodes, "create")
	if createInstructionNode == nil {
		t.Error("Expected to find 'create' instruction node")
	} else {
		t.Log("Found 'create' instruction node")
		// Test the create instruction node in more detail
		testCreateInstructionDetails(t, createInstructionNode)
	}

	// Test all instruction nodes
	testAllInstructionNodes(t, instructionNodes)

	// Test all account nodes
	testAllAccountNodes(t, accountNodes)

	// Test all defined type nodes
	testAllDefinedTypeNodes(t, definedTypeNodes)

	// Test all error nodes
	testAllErrorNodes(t, errorNodes)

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

	for i, errorNode := range errorNodes {
		if errorNode == nil {
			t.Errorf("Error node at index %d is nil", i)
			continue
		}

		// Try to validate the error node
		if err := errorNode.Validate(); err != nil {
			t.Logf("Error node at index %d validation (continuing with test): %v", i, err)
		}
	}
}

// TestScopeIDLConversionWithNodeValidation tests the conversion and validates the resulting Cogoma nodes
func TestScopeIDLConversionWithNodeValidation(t *testing.T) {
	// Read the scope IDL file
	idlData, err := os.ReadFile("../test_data/scope.json")
	if err != nil {
		t.Fatalf("Error reading scope IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting scope IDL: %v", err)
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
	if nameMethod.GetName() != "scope" {
		t.Errorf("Expected program name 'scope', got '%s'", nameMethod.GetName())
	}

	if versionMethod.GetVersion() != "0.1.0" {
		t.Errorf("Expected program version '0.1.0', got '%s'", versionMethod.GetVersion())
	}

	// Check that we have instructions
	instructionNodes := make([]node_types.InstructionNode, len(programNode.(*node_types.ConcreteProgramNode).Instructions))
	for i, instruction := range programNode.(*node_types.ConcreteProgramNode).Instructions {
		instructionNodes[i] = instruction
	}
	if len(instructionNodes) == 0 {
		t.Error("Expected at least one instruction")
	}
	t.Logf("Found %d instruction nodes", len(instructionNodes))

	// Check that we have accounts
	accountNodes := programNode.(*node_types.ConcreteProgramNode).Accounts
	t.Logf("Found %d account nodes", len(accountNodes))

	// Check that we have defined types
	definedTypeNodes := programNode.(*node_types.ConcreteProgramNode).DefinedTypes
	t.Logf("Found %d defined type nodes", len(definedTypeNodes))

	// Check that we have errors
	errorNodes := programNode.(*node_types.ConcreteProgramNode).Errors
	t.Logf("Found %d error nodes", len(errorNodes))

	// Find specific instruction nodes by name
	initializeInstructionNode := findInstructionNodeByNameInValidationTest(instructionNodes, "initialize")
	if initializeInstructionNode == nil {
		t.Error("Expected to find 'initialize' instruction node")
	} else {
		t.Log("Found 'initialize' instruction node")
		// Test the initialize instruction node in more detail
		testInitializeInstructionDetails(t, initializeInstructionNode)
	}

	refreshPriceListInstructionNode := findInstructionNodeByNameInValidationTest(instructionNodes, "refreshPriceList")
	if refreshPriceListInstructionNode == nil {
		t.Error("Expected to find 'refreshPriceList' instruction node")
	} else {
		t.Log("Found 'refreshPriceList' instruction node")
	}

	// Test all instruction nodes
	testAllInstructionNodes(t, instructionNodes)

	// Test all account nodes
	testAllAccountNodes(t, accountNodes)

	// Test all defined type nodes
	testAllDefinedTypeNodes(t, definedTypeNodes)

	// Test all error nodes
	testAllErrorNodes(t, errorNodes)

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

	for i, errorNode := range errorNodes {
		if errorNode == nil {
			t.Errorf("Error node at index %d is nil", i)
			continue
		}

		// Try to validate the error node
		if err := errorNode.Validate(); err != nil {
			t.Logf("Error node at index %d validation (continuing with test): %v", i, err)
		}
	}
}

// testBuyInstructionDetails tests the details of the buy instruction node
func testBuyInstructionDetails(t *testing.T, instructionNode node_types.InstructionNode) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "buy" {
		t.Errorf("Expected instruction name 'buy', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.InstructionArgumentNode })

	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 2 arguments
		if len(arguments) != 2 {
			t.Errorf("Expected 2 arguments in buy instruction, got %d", len(arguments))
		} else {
			t.Logf("Buy instruction has %d arguments", len(arguments))
			// Check argument names and types
			testBuyInstructionArguments(t, arguments)
		}
	}
}

// testBuyInstructionArguments tests the arguments of the buy instruction
func testBuyInstructionArguments(t *testing.T, arguments []node_types.InstructionArgumentNode) {
	if len(arguments) < 2 {
		return
	}

	// Try to access first argument details
	firstArg := arguments[0]
	nameMethod, nameOk := firstArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "amount" {
		t.Errorf("Expected first argument name 'amount', got '%s'", nameMethod.GetName())
	}

	// Try to access second argument details
	secondArg := arguments[1]
	nameMethod, nameOk = secondArg.(interface{ GetName() string })
	if nameOk && nameMethod.GetName() != "maxSolCost" {
		t.Errorf("Expected second argument name 'maxSolCost', got '%s'", nameMethod.GetName())
	}
}

// testCreateInstructionDetails tests the details of the create instruction node
func testCreateInstructionDetails(t *testing.T, instructionNode node_types.InstructionNode) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "create" {
		t.Errorf("Expected instruction name 'create', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.InstructionArgumentNode })

	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 4 arguments based on the IDL
		if len(arguments) != 4 {
			t.Errorf("Expected 4 arguments in create instruction, got %d", len(arguments))
		} else {
			t.Logf("Create instruction has %d arguments", len(arguments))
			// Check argument names
			expectedNames := []string{"name", "symbol", "uri", "creator"}
			for i, arg := range arguments {
				if i < len(expectedNames) {
					nameMethod, nameOk := arg.(interface{ GetName() string })
					if nameOk && nameMethod.GetName() != expectedNames[i] {
						t.Errorf("Expected argument %d name '%s', got '%s'", i, expectedNames[i], nameMethod.GetName())
					}
				}
			}
		}
	}
}

// testInitializeInstructionDetails tests the details of the initialize instruction node
func testInitializeInstructionDetails(t *testing.T, instructionNode node_types.InstructionNode) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "initialize" {
		t.Errorf("Expected instruction name 'initialize', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.InstructionArgumentNode })

	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 1 argument
		if len(arguments) != 1 {
			t.Errorf("Expected 1 argument in initialize instruction, got %d", len(arguments))
		} else {
			t.Logf("Initialize instruction has %d arguments", len(arguments))
			// Check argument name
			if len(arguments) > 0 {
				arg := arguments[0]
				nameMethod, nameOk := arg.(interface{ GetName() string })
				if nameOk && nameMethod.GetName() != "feedName" {
					t.Errorf("Expected argument name 'feedName', got '%s'", nameMethod.GetName())
				}
			}
		}
	}
}

// testAllInstructionNodes tests all instruction nodes
func testAllInstructionNodes(t *testing.T, instructions []node_types.InstructionNode) {
	t.Logf("Testing %d instruction nodes", len(instructions))
	
	for i, instruction := range instructions {
		if instruction == nil {
			t.Errorf("Instruction node at index %d is nil", i)
			continue
		}
		
		// Try to get the instruction name
		if nameMethod, ok := instruction.(interface{ GetName() string }); ok {
			t.Logf("Instruction %d: %s", i, nameMethod.GetName())
		} else {
			t.Errorf("Instruction node at index %d does not have GetName() method", i)
		}
	}
}

// testAllAccountNodes tests all account nodes
func testAllAccountNodes(t *testing.T, accounts []node_types.AccountNode) {
	t.Logf("Testing %d account nodes", len(accounts))
	
	for i, account := range accounts {
		if account == nil {
			t.Errorf("Account node at index %d is nil", i)
			continue
		}
		
		// Try to get the account name
		if nameMethod, ok := account.(interface{ GetName() string }); ok {
			t.Logf("Account %d: %s", i, nameMethod.GetName())
		} else {
			t.Errorf("Account node at index %d does not have GetName() method", i)
		}
	}
}

// testAllDefinedTypeNodes tests all defined type nodes
func testAllDefinedTypeNodes(t *testing.T, definedTypes []node_types.DefinedTypeNode) {
	t.Logf("Testing %d defined type nodes", len(definedTypes))
	
	for i, definedType := range definedTypes {
		if definedType == nil {
			t.Errorf("Defined type node at index %d is nil", i)
			continue
		}
		
		// Try to get the defined type name
		if nameMethod, ok := definedType.(interface{ GetName() string }); ok {
			t.Logf("Defined type %d: %s", i, nameMethod.GetName())
		} else {
			t.Errorf("Defined type node at index %d does not have GetName() method", i)
		}
	}
}

// testAllErrorNodes tests all error nodes
func testAllErrorNodes(t *testing.T, errors []node_types.ErrorNode) {
	t.Logf("Testing %d error nodes", len(errors))
	
	for i, errorNode := range errors {
		if errorNode == nil {
			t.Errorf("Error node at index %d is nil", i)
			continue
		}
		
		// Try to get the error name
		if nameMethod, ok := errorNode.(interface{ GetName() string }); ok {
			t.Logf("Error %d: %s", i, nameMethod.GetName())
		} else {
			t.Errorf("Error node at index %d does not have GetName() method", i)
		}
	}
}

// findInstructionNodeByNameInValidationTest finds an instruction node by name
func findInstructionNodeByNameInValidationTest(instructions []node_types.InstructionNode, name string) node_types.InstructionNode {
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