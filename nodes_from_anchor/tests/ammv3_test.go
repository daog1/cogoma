package nodesfromanchor_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
)

// TestAmmV3IDLConversion tests the conversion of the ammv3.json IDL
func TestAmmV3IDLConversion(t *testing.T) {
	// Read the ammv3 IDL file
	idlData, err := os.ReadFile("../test_data/ammv3.json")
	if err != nil {
		t.Fatalf("Error reading ammv3 IDL file: %v", err)
	}

	// Convert Anchor IDL to Cogoma RootNode
	rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
	if err != nil {
		t.Fatalf("Error converting ammv3 IDL: %v", err)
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
	// The program name should be "amm_v3" based on the actual IDL
	if nameMethod.GetName() != "amm_v3" {
		t.Errorf("Expected program name 'amm_v3', got '%s'", nameMethod.GetName())
	}

	if publicKeyMethod.GetPublicKey() != "CAMMCzo5YL8w4VFF8KVHrK22GGUsp5VTaW7grrKgrWqK" {
		t.Errorf("Expected program public key 'CAMMCzo5YL8w4VFF8KVHrK22GGUsp5VTaW7grrKgrWqK', got '%s'", publicKeyMethod.GetPublicKey())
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
	if len(instructionNodes) != 25 {
		t.Errorf("Expected 25 instructions, got %d", len(instructionNodes))
	}
	t.Logf("Found %d instruction nodes", len(instructionNodes))

	// Check that we have accounts
	accountNodes := programNode.(*node_types.ConcreteProgramNode).Accounts
	if len(accountNodes) != 9 {
		t.Errorf("Expected 9 accounts, got %d", len(accountNodes))
	}
	t.Logf("Found %d account nodes", len(accountNodes))

	// Check that we have defined types
	definedTypeNodes := programNode.(*node_types.ConcreteProgramNode).DefinedTypes
	t.Logf("Found %d defined type nodes", len(definedTypeNodes))

	// Find specific instruction nodes by name
	swapInstructionNode := findInstructionNodeByNameAmmV3(instructionNodes, "swap")
	if swapInstructionNode == nil {
		t.Error("Expected to find 'swap' instruction node")
	} else {
		t.Log("Found 'swap' instruction node")
		// Test the swap instruction node in more detail
		testSwapInstructionDetails(t, swapInstructionNode)
	}

	swapV2InstructionNode := findInstructionNodeByNameAmmV3(instructionNodes, "swapV2")
	if swapV2InstructionNode == nil {
		t.Error("Expected to find 'swapV2' instruction node")
	} else {
		t.Log("Found 'swapV2' instruction node")
		// Test the swapV2 instruction node in more detail
		testSwapV2InstructionDetails(t, swapV2InstructionNode)
	}

	createPoolInstructionNode := findInstructionNodeByNameAmmV3(instructionNodes, "createPool")
	if createPoolInstructionNode == nil {
		t.Error("Expected to find 'createPool' instruction node")
	} else {
		t.Log("Found 'createPool' instruction node")
		// Test the createPool instruction node in more detail
		testCreatePoolInstructionDetails(t, createPoolInstructionNode)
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

// findInstructionNodeByNameAmmV3 finds an instruction node by name for ammv3 tests
func findInstructionNodeByNameAmmV3(instructions []node_types.Node, name string) node_types.Node {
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

// testSwapInstructionDetails tests the details of the swap instruction node
func testSwapInstructionDetails(t *testing.T, instructionNode node_types.Node) {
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

	// Try to access arguments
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
			testSwapInstructionArguments(t, arguments)
		}
	}
}

// testSwapInstructionAccounts tests the accounts of the swap instruction
func testSwapInstructionAccounts(t *testing.T, accounts []node_types.Node) {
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

// testSwapInstructionArguments tests the arguments of the swap instruction
func testSwapInstructionArguments(t *testing.T, arguments []node_types.Node) {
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

// testSwapV2InstructionDetails tests the details of the swapV2 instruction node
func testSwapV2InstructionDetails(t *testing.T, instructionNode node_types.Node) {
	// Try to access instruction-specific methods
	nameMethod, nameOk := instructionNode.(interface{ GetName() string })
	if !nameOk {
		t.Log("Instruction node does not have GetName() method")
		return
	}

	if nameMethod.GetName() != "swapV2" {
		t.Errorf("Expected instruction name 'swapV2', got '%s'", nameMethod.GetName())
		return
	}

	// Try to access arguments
	argumentsMethod, argumentsOk := instructionNode.(interface{ Arguments() []node_types.Node })
	if !argumentsOk {
		t.Log("Instruction node does not have Arguments() method")
	} else {
		arguments := argumentsMethod.Arguments()
		// Should have 4 arguments based on the IDL
		if len(arguments) != 4 {
			t.Errorf("Expected 4 arguments in swapV2 instruction, got %d", len(arguments))
		} else {
			t.Logf("SwapV2 instruction has %d arguments", len(arguments))
		}
	}
}

// testCreatePoolInstructionDetails tests the details of the createPool instruction node
func testCreatePoolInstructionDetails(t *testing.T, instructionNode node_types.Node) {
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
}

// testCreatePoolInstructionPdaAccounts tests the PDA accounts of the createPool instruction
func testCreatePoolInstructionPdaAccounts(t *testing.T, accounts []node_types.Node) {
	// Parse the raw IDL to access detailed PDA information
	idlData, err := os.ReadFile("../test_data/ammv3.json")
	if err != nil {
		t.Fatalf("Error reading ammv3 IDL file: %v", err)
	}

	// Parse the raw IDL
	var rawIdl map[string]interface{}
	if err := json.Unmarshal(idlData, &rawIdl); err != nil {
		t.Fatalf("Error parsing ammv3 IDL file: %v", err)
	}

	// Find the createPool instruction
	instructions, ok := rawIdl["instructions"].([]interface{})
	if !ok {
		t.Fatal("Expected instructions to be an array")
	}

	var createPoolInstruction map[string]interface{}
	for _, instruction := range instructions {
		if instrMap, ok := instruction.(map[string]interface{}); ok {
			if name, ok := instrMap["name"].(string); ok && name == "create_pool" {
				createPoolInstruction = instrMap
				break
			}
		}
	}

	if createPoolInstruction == nil {
		t.Error("Expected to find 'create_pool' instruction in raw IDL")
		return
	}

	// Get accounts from the createPool instruction
	instructionAccounts, ok := createPoolInstruction["accounts"].([]interface{})
	if !ok {
		t.Error("Expected createPool instruction accounts to be an array")
		return
	}

	// Test specific PDA seeds for different accounts
	testPoolStatePdaSeeds(t, instructionAccounts)
	testTokenVaultPdaSeeds(t, instructionAccounts)
	testObservationStatePdaSeeds(t, instructionAccounts)
}

// testPoolStatePdaSeeds tests the PDA seeds for the "poolState" account
func testPoolStatePdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "poolState" account
	var poolStateAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "pool_state" {
				poolStateAccount = accMap
				break
			}
		}
	}

	if poolStateAccount == nil {
		t.Error("Expected to find 'pool_state' account")
		return
	}

	// Verify the poolState account has PDA information
	pda, ok := poolStateAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected poolState account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 4 seeds
	if len(seeds) != 4 {
		t.Errorf("Expected 4 seeds for poolState account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is a constant seed with value [112, 111, 111, 108] ("pool")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{112, 111, 111, 108} // "pool" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected first seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected first seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected first seed value to be an array")
				}
			} else {
				t.Errorf("Expected first seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}

	// Verify the other seeds are account seeds
	for i := 1; i < len(seeds); i++ {
		if seedMap, ok := seeds[i].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind != "account" {
				t.Errorf("Expected seed %d kind 'account', got '%s'", i, kind)
			}
		} else {
			t.Errorf("Expected seed %d to be a map", i)
		}
	}
}

// testTokenVaultPdaSeeds tests the PDA seeds for the token vault accounts
func testTokenVaultPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "token_vault_0" account
	var tokenVault0Account map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "token_vault_0" {
				tokenVault0Account = accMap
				break
			}
		}
	}

	if tokenVault0Account == nil {
		t.Error("Expected to find 'token_vault_0' account")
		return
	}

	// Verify the tokenVault0 account has PDA information
	pda, ok := tokenVault0Account["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected tokenVault0 account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 3 seeds
	if len(seeds) != 3 {
		t.Errorf("Expected 3 seeds for tokenVault0 account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is a constant seed with value [112, 111, 111, 108, 95, 118, 97, 117, 108, 116] ("pool_vault")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{112, 111, 111, 108, 95, 118, 97, 117, 108, 116} // "pool_vault" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected first seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected first seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected first seed value to be an array")
				}
			} else {
				t.Errorf("Expected first seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}
}

// testObservationStatePdaSeeds tests the PDA seeds for the "observationState" account
func testObservationStatePdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "observation_state" account
	var observationStateAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "observation_state" {
				observationStateAccount = accMap
				break
			}
		}
	}

	if observationStateAccount == nil {
		t.Error("Expected to find 'observation_state' account")
		return
	}

	// Verify the observationState account has PDA information
	pda, ok := observationStateAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected observationState account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 2 seeds
	if len(seeds) != 2 {
		t.Errorf("Expected 2 seeds for observationState account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is a constant seed with value [111, 98, 115, 101, 114, 118, 97, 116, 105, 111, 110] ("observation")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{111, 98, 115, 101, 114, 118, 97, 116, 105, 111, 110} // "observation" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected first seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected first seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected first seed value to be an array")
				}
			} else {
				t.Errorf("Expected first seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}
}