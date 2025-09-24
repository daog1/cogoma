package node_types

import (
	"os"
	"testing"

	"github.com/bytedance/sonic"
	"github.com/stretchr/testify/assert"
)

func TestFromJSONNode_SystemJson_Basic(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Create root node from JSON
	node, err := FromJSONRoot(&jsonNode)
	assert.NoError(t, err)

	// Check that we got the right type
	rootNode := node
	//assert.True(t, ok)
	assert.NotNil(t, rootNode)

	// Check root node values
	assert.Equal(t, NodeKindRoot, rootNode.Kind())
	assert.Equal(t, "codama", rootNode.Standard)
	assert.Equal(t, CodamaVersionV1, rootNode.Version)

	// Check program node
	programNode := rootNode.Program
	assert.NotNil(t, programNode)
	concreteProgramNode, ok := programNode.(*ConcreteProgramNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindProgram, concreteProgramNode.Kind())
	assert.Equal(t, "system", concreteProgramNode.Name)
	assert.Equal(t, "11111111111111111111111111111111", concreteProgramNode.PublicKey)
	assert.Equal(t, ProgramVersion("0.0.1"), concreteProgramNode.Version)
	assert.Equal(t, OriginShank, *concreteProgramNode.Origin)

	// Check accounts
	assert.Equal(t, 1, len(concreteProgramNode.Accounts))
	accountNode := concreteProgramNode.Accounts[0]
	concreteAccountNode, ok := accountNode.(*ConcreteAccountNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindAccount, concreteAccountNode.Kind())
	assert.Equal(t, "nonce", concreteAccountNode.Name)
	assert.Equal(t, 80, *concreteAccountNode.Size)

	// Check instructions
	assert.Equal(t, 13, len(concreteProgramNode.Instructions))

	// Check first instruction (createAccount)
	firstInstruction := concreteProgramNode.Instructions[0]
	concreteInstructionNode, ok := firstInstruction.(*ConcreteInstructionNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindInstruction, concreteInstructionNode.Kind())
	assert.Equal(t, "createAccount", concreteInstructionNode.Name)
	assert.Equal(t, 2, len(concreteInstructionNode.Accounts))
	assert.Equal(t, 4, len(concreteInstructionNode.Arguments))

	// Check defined types
	assert.Equal(t, 2, len(concreteProgramNode.DefinedTypes))

	// Check first defined type (nonceVersion)
	firstDefinedType := concreteProgramNode.DefinedTypes[0]
	concreteDefinedTypeNode, ok := firstDefinedType.(*ConcreteDefinedTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindDefinedType, concreteDefinedTypeNode.Kind())
	assert.Equal(t, "nonceVersion", concreteDefinedTypeNode.Name)

	// Check errors
	assert.Equal(t, 9, len(concreteProgramNode.Errors))

	// Check first error
	firstError := concreteProgramNode.Errors[0]
	concreteErrorNode, ok := firstError.(*ConcreteErrorNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindError, concreteErrorNode.Kind())
	assert.Equal(t, "accountAlreadyInUse", concreteErrorNode.Name)
	assert.Equal(t, 0, concreteErrorNode.Code)
	assert.Equal(t, "an account with the same address already exists", concreteErrorNode.Message)
}

/*
func TestFromJSONNode_SystemJson_Instruction(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Get the program node
	programNode := jsonNode.Get("program")
	assert.True(t, programNode.Valid())

	// Find the createAccount instruction
	instructionsNode := programNode.Get("instructions")
	assert.True(t, instructionsNode.Valid())

	instructionsArray, err := instructionsNode.ArrayUseNode()
	assert.NoError(t, err)
	assert.True(t, len(instructionsArray) > 0)

	// Find createAccount instruction (first one)
	createAccountInstructionNode := instructionsArray[0]

	// Create instruction node from JSON
	node, err := FromJSONInstructionNode(&createAccountInstructionNode)
	assert.NoError(t, err)

	// Check that we got the right type
	concreteInstructionNode, ok := node.(*ConcreteInstructionNode)
	assert.True(t, ok)
	assert.NotNil(t, concreteInstructionNode)

	// Check instruction values
	assert.Equal(t, NodeKindInstruction, concreteInstructionNode.Kind())
	assert.Equal(t, "createAccount", concreteInstructionNode.Name)
	assert.Equal(t, 2, len(concreteInstructionNode.Accounts))
	assert.Equal(t, 4, len(concreteInstructionNode.Arguments))
	assert.Equal(t, 1, len(concreteInstructionNode.Discriminators))
	assert.Equal(t, 1, len(concreteInstructionNode.ByteDeltas))

	// Check accounts
	payerAccount := concreteInstructionNode.Accounts[0]
	concretePayerAccount, ok := payerAccount.(*ConcreteInstructionAccountNode)
	assert.True(t, ok)
	assert.Equal(t, "payer", concretePayerAccount.Name)

	newAccount := concreteInstructionNode.Accounts[1]
	concreteNewAccount, ok := newAccount.(*ConcreteInstructionAccountNode)
	assert.True(t, ok)
	assert.Equal(t, "newAccount", concreteNewAccount.Name)

	// Check arguments
	discriminatorArg := concreteInstructionNode.Arguments[0]
	concreteDiscriminatorArg, ok := discriminatorArg.(*ConcreteInstructionArgumentNode)
	assert.True(t, ok)
	assert.Equal(t, "discriminator", concreteDiscriminatorArg.Name)

	lamportsArg := concreteInstructionNode.Arguments[1]
	concreteLamportsArg, ok := lamportsArg.(*ConcreteInstructionArgumentNode)
	assert.True(t, ok)
	assert.Equal(t, "lamports", concreteLamportsArg.Name)

	spaceArg := concreteInstructionNode.Arguments[2]
	concreteSpaceArg, ok := spaceArg.(*ConcreteInstructionArgumentNode)
	assert.True(t, ok)
	assert.Equal(t, "space", concreteSpaceArg.Name)

	programAddressArg := concreteInstructionNode.Arguments[3]
	concreteProgramAddressArg, ok := programAddressArg.(*ConcreteInstructionArgumentNode)
	assert.True(t, ok)
	assert.Equal(t, "programAddress", concreteProgramAddressArg.Name)
} */

func TestFromJSONNode_Token2022_Root(t *testing.T) {
	data, err := os.ReadFile("./test_data/token2022.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Create root node from JSON
	rootNode, err := FromJSONRoot(&jsonNode)
	assert.NoError(t, err)

	// Check that we got the right type
	//rootNode, ok := node.(*RootNode)
	print(rootNode)
	//assert.True(t, ok)
}
func TestFromJSONNode_SystemJson_Root(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Create root node from JSON
	rootNode, err := FromJSONRoot(&jsonNode)
	assert.NoError(t, err)

	// Check that we got the right type
	//rootNode, ok := node.(*RootNode)
	//assert.True(t, ok)
	assert.NotNil(t, rootNode)

	// Check root node values
	assert.Equal(t, NodeKindRoot, rootNode.Kind())
	assert.Equal(t, "codama", rootNode.Standard)
	assert.Equal(t, CodamaVersionV1, rootNode.Version)

	// Check program node
	programNode := rootNode.Program
	assert.NotNil(t, programNode)
	concreteProgramNode, ok := programNode.(*ConcreteProgramNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindProgram, concreteProgramNode.Kind())
	assert.Equal(t, "system", concreteProgramNode.Name)
	assert.Equal(t, "11111111111111111111111111111111", concreteProgramNode.PublicKey)
	assert.Equal(t, ProgramVersion("0.0.1"), concreteProgramNode.Version)
	assert.Equal(t, OriginShank, *concreteProgramNode.Origin)

	// Check accounts
	assert.Equal(t, 1, len(concreteProgramNode.Accounts))
	accountNode := concreteProgramNode.Accounts[0]
	concreteAccountNode, ok := accountNode.(*ConcreteAccountNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindAccount, concreteAccountNode.Kind())
	assert.Equal(t, "nonce", concreteAccountNode.Name)
	assert.Equal(t, 80, *concreteAccountNode.Size)

	// Check instructions
	assert.Equal(t, 13, len(concreteProgramNode.Instructions))

	// Check first instruction (createAccount)
	firstInstruction := concreteProgramNode.Instructions[0]
	concreteInstructionNode, ok := firstInstruction.(*ConcreteInstructionNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindInstruction, concreteInstructionNode.Kind())
	assert.Equal(t, "createAccount", concreteInstructionNode.Name)
	assert.Equal(t, 2, len(concreteInstructionNode.Accounts))
	assert.Equal(t, 4, len(concreteInstructionNode.Arguments))

	// Check defined types
	assert.Equal(t, 2, len(concreteProgramNode.DefinedTypes))

	// Check first defined type (nonceVersion)
	firstDefinedType := concreteProgramNode.DefinedTypes[0]
	concreteDefinedTypeNode, ok := firstDefinedType.(*ConcreteDefinedTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindDefinedType, concreteDefinedTypeNode.Kind())
	assert.Equal(t, "nonceVersion", concreteDefinedTypeNode.Name)

	// Check errors
	assert.Equal(t, 9, len(concreteProgramNode.Errors))

	// Check first error
	firstError := concreteProgramNode.Errors[0]
	concreteErrorNode, ok := firstError.(*ConcreteErrorNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindError, concreteErrorNode.Kind())
	assert.Equal(t, "accountAlreadyInUse", concreteErrorNode.Name)
	assert.Equal(t, 0, concreteErrorNode.Code)
	assert.Equal(t, "an account with the same address already exists", concreteErrorNode.Message)
}

/*
func TestFromJSONNodePtr_SystemJson_Root2(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Create root node pointer from JSON
	// We need to get the root node type for the field parameter
	var rootNodePtr *RootNode
	nodePtr, err := FromJSONNodePtr(reflect.TypeOf(rootNodePtr), &jsonNode)
	assert.NoError(t, err)
	assert.NotNil(t, nodePtr)

	// Check that we got the right type
	rootNode, ok := (*nodePtr).(*RootNode)
	assert.True(t, ok)
	assert.NotNil(t, rootNode)

	// Check root node values
	assert.Equal(t, NodeKindRoot, rootNode.Kind())
	assert.Equal(t, "codama", rootNode.Standard)
	assert.Equal(t, CodamaVersionV1, rootNode.Version)

	// Check program node
	programNode := rootNode.Program
	assert.NotNil(t, programNode)
	concreteProgramNode, ok := programNode.(*ConcreteProgramNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindProgram, concreteProgramNode.Kind())
	assert.Equal(t, "system", concreteProgramNode.Name)
	assert.Equal(t, "11111111111111111111111111111111", concreteProgramNode.PublicKey)
	assert.Equal(t, ProgramVersion("0.0.1"), concreteProgramNode.Version)
	assert.Equal(t, OriginShank, *concreteProgramNode.Origin)

	// Check accounts
	assert.Equal(t, 1, len(concreteProgramNode.Accounts))
	accountNode := concreteProgramNode.Accounts[0]
	concreteAccountNode, ok := accountNode.(*ConcreteAccountNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindAccount, concreteAccountNode.Kind())
	assert.Equal(t, "nonce", concreteAccountNode.Name)
	assert.Equal(t, 80, *concreteAccountNode.Size)

	// Check instructions
	assert.Equal(t, 13, len(concreteProgramNode.Instructions))

	// Check first instruction (createAccount)
	firstInstruction := concreteProgramNode.Instructions[0]
	concreteInstructionNode, ok := firstInstruction.(*ConcreteInstructionNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindInstruction, concreteInstructionNode.Kind())
	assert.Equal(t, "createAccount", concreteInstructionNode.Name)
	assert.Equal(t, 2, len(concreteInstructionNode.Accounts))
	assert.Equal(t, 4, len(concreteInstructionNode.Arguments))

	// Check defined types
	assert.Equal(t, 2, len(concreteProgramNode.DefinedTypes))

	// Check first defined type (nonceVersion)
	firstDefinedType := concreteProgramNode.DefinedTypes[0]
	concreteDefinedTypeNode, ok := firstDefinedType.(*ConcreteDefinedTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindDefinedType, concreteDefinedTypeNode.Kind())
	assert.Equal(t, "nonceVersion", concreteDefinedTypeNode.Name)

	// Check errors
	assert.Equal(t, 9, len(concreteProgramNode.Errors))

	// Check first error
	firstError := concreteProgramNode.Errors[0]
	concreteErrorNode, ok := firstError.(*ConcreteErrorNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindError, concreteErrorNode.Kind())
	assert.Equal(t, "accountAlreadyInUse", concreteErrorNode.Name)
	assert.Equal(t, 0, concreteErrorNode.Code)
	assert.Equal(t, "an account with the same address already exists", concreteErrorNode.Message)
}

func TestFromJSONNodePtr_SystemJson_Root(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Create root node pointer from JSON
	nodePtr, err := FromJSONNodePtr(reflect.TypeOf(&RootNode{}), &jsonNode)
	assert.NoError(t, err)
	assert.NotNil(t, nodePtr)

	// Check that we got the right type
	rootNode, ok := (*nodePtr).(*RootNode)
	assert.True(t, ok)
	assert.NotNil(t, rootNode)

	// Check root node values
	assert.Equal(t, NodeKindRoot, rootNode.Kind())
	assert.Equal(t, "codama", rootNode.Standard)
	assert.Equal(t, CodamaVersionV1, rootNode.Version)

	// Check program node
	programNode := rootNode.Program
	assert.NotNil(t, programNode)
	concreteProgramNode, ok := programNode.(*ConcreteProgramNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindProgram, concreteProgramNode.Kind())
	assert.Equal(t, "system", concreteProgramNode.Name)
	assert.Equal(t, "11111111111111111111111111111111", concreteProgramNode.PublicKey)
	assert.Equal(t, ProgramVersion("0.0.1"), concreteProgramNode.Version)
	assert.Equal(t, OriginShank, *concreteProgramNode.Origin)

	// Check accounts
	assert.Equal(t, 1, len(concreteProgramNode.Accounts))
	accountNode := concreteProgramNode.Accounts[0]
	concreteAccountNode, ok := accountNode.(*ConcreteAccountNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindAccount, concreteAccountNode.Kind())
	assert.Equal(t, "nonce", concreteAccountNode.Name)
	assert.Equal(t, 80, *concreteAccountNode.Size)

	// Check account data structure
	assert.NotNil(t, concreteAccountNode.Data)
	structTypeNode, ok := concreteAccountNode.Data.(*StructTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindStructType, structTypeNode.Kind())
	assert.Equal(t, 5, len(structTypeNode.Fields))

	// Check instructions
	assert.Equal(t, 13, len(concreteProgramNode.Instructions))

	// Check first instruction (createAccount)
	firstInstruction := concreteProgramNode.Instructions[0]
	concreteInstructionNode, ok := firstInstruction.(*ConcreteInstructionNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindInstruction, concreteInstructionNode.Kind())
	assert.Equal(t, "createAccount", concreteInstructionNode.Name)
	assert.Equal(t, 2, len(concreteInstructionNode.Accounts))
	assert.Equal(t, 4, len(concreteInstructionNode.Arguments))
	assert.Equal(t, 1, len(concreteInstructionNode.Discriminators))
	assert.Equal(t, 1, len(concreteInstructionNode.ByteDeltas))

	// Check defined types
	assert.Equal(t, 2, len(concreteProgramNode.DefinedTypes))

	// Check first defined type (nonceVersion)
	firstDefinedType := concreteProgramNode.DefinedTypes[0]
	concreteDefinedTypeNode, ok := firstDefinedType.(*ConcreteDefinedTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindDefinedType, concreteDefinedTypeNode.Kind())
	assert.Equal(t, "nonceVersion", concreteDefinedTypeNode.Name)

	// Check errors
	assert.Equal(t, 9, len(concreteProgramNode.Errors))

	// Check first error
	firstError := concreteProgramNode.Errors[0]
	concreteErrorNode, ok := firstError.(*ConcreteErrorNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindError, concreteErrorNode.Kind())
	assert.Equal(t, "accountAlreadyInUse", concreteErrorNode.Name)
	assert.Equal(t, 0, concreteErrorNode.Code)
	assert.Equal(t, "an account with the same address already exists", concreteErrorNode.Message)
}
*/
/*
func TestFromJSONNode_SystemJson_Account(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Get the program node
	programNode := jsonNode.Get("program")
	assert.True(t, programNode.Valid())

	// Get the nonce account
	accountsNode := programNode.Get("accounts")
	assert.True(t, accountsNode.Valid())

	accountsArray, err := accountsNode.ArrayUseNode()
	assert.NoError(t, err)
	assert.True(t, len(accountsArray) > 0)

	nonceAccountNode := accountsArray[0]

	// Create account node from JSON
	node, err := FromJSONRoot(&nonceAccountNode)
	assert.NoError(t, err)

	// Check that we got the right type
	concreteAccountNode, ok := node.(*ConcreteAccountNode)
	assert.True(t, ok)
	assert.NotNil(t, concreteAccountNode)

	// Check account values
	assert.Equal(t, NodeKindAccount, concreteAccountNode.Kind())
	assert.Equal(t, "nonce", concreteAccountNode.Name)
	assert.Equal(t, 80, *concreteAccountNode.Size)

	// Debug: Print the Data field
	t.Logf("Data field: %+v", concreteAccountNode.Data)

	// Check data structure
	assert.NotNil(t, concreteAccountNode.Data)
	structTypeNode, ok := concreteAccountNode.Data.(*StructTypeNode)
	assert.True(t, ok)
	assert.Equal(t, NodeKindStructType, structTypeNode.Kind())
	assert.Equal(t, 5, len(structTypeNode.Fields))
}

/*
func TestFromJSONNode_SystemJson_DefinedType(t *testing.T) {
	// Read the system.json file
	data, err := os.ReadFile("./test_data/system.json")
	assert.NoError(t, err)

	// Parse the JSON into an ast.Node
	jsonNode, err := sonic.Get(data)
	assert.NoError(t, err)

	// Get the program node
	programNode := jsonNode.Get("program")
	assert.True(t, programNode.Valid())

	// Get defined types
	definedTypesNode := programNode.Get("definedTypes")
	assert.True(t, definedTypesNode.Valid())

	definedTypesArray, err := definedTypesNode.ArrayUseNode()
	assert.NoError(t, err)
	assert.Equal(t, 2, len(definedTypesArray))

	// Check nonceVersion defined type
	nonceVersionNode := definedTypesArray[0]

	// Create defined type node from JSON
	node, err := FromJSONDefinedTypeNode(&nonceVersionNode)
	assert.NoError(t, err)

	concreteDefinedTypeNode, ok := node.(*ConcreteDefinedTypeNode)
	assert.True(t, ok)
	assert.NotNil(t, concreteDefinedTypeNode)

	assert.Equal(t, NodeKindDefinedType, concreteDefinedTypeNode.Kind())
	assert.Equal(t, "nonceVersion", concreteDefinedTypeNode.Name)
}
*/
