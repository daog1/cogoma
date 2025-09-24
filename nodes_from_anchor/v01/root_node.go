package v01

import (
	"fmt"

	"github.com/bytedance/sonic"
	node_types "github.com/daog1/cogoma/node_types"
)

// boolToBoolModifier converts a bool value to a BoolModifier
func boolToBoolModifier(value bool) node_types.BoolModifier {
	if value {
		return node_types.BoolModifierTrue
	}
	return node_types.BoolModifierFalse
}

// RootNodeFromAnchorV01 converts an Anchor IDL v0.1 to a Cogoma RootNode
func RootNodeFromAnchorV01(idl []byte) (*node_types.RootNode, error) {
	var program IdlV01
	if err := sonic.Unmarshal(idl, &program); err != nil {
		return nil, fmt.Errorf("failed to unmarshal IDL: %w", err)
	}

	programNode, err := programNodeFromAnchorV01(&program)
	if err != nil {
		return nil, fmt.Errorf("failed to convert program node: %w", err)
	}

	// Create the root node
	rootNode := node_types.NewRootNode(programNode)

	return rootNode, nil
}

// programNodeFromAnchorV01 converts an Anchor IDL v0.1 program to a Cogoma ProgramNode
func programNodeFromAnchorV01(idl *IdlV01) (node_types.ProgramNode, error) {
	// Convert accounts
	accounts := make([]node_types.Node, 0)
	for _, account := range idl.Accounts {
		accountNode, err := accountNodeFromAnchorV01(&account, idl.Types)
		if err != nil {
			return nil, fmt.Errorf("failed to convert account node: %w", err)
		}
		accounts = append(accounts, accountNode)
	}

	// Convert instructions
	instructions := make([]node_types.Node, 0)
	for _, instruction := range idl.Instructions {
		instructionNode, err := instructionNodeFromAnchorV01(&instruction, accounts)
		if err != nil {
			return nil, fmt.Errorf("failed to convert instruction node: %w", err)
		}
		instructions = append(instructions, instructionNode)
	}

	// Convert defined types (filter out account types)
	definedTypes := make([]node_types.Node, 0)
	typeNames := make(map[string]bool)
	for _, account := range idl.Accounts {
		typeNames[account.Name] = true
	}

	for _, definedType := range idl.Types {
		// Skip types that are also accounts
		if typeNames[definedType.Name] {
			continue
		}

		definedTypeNode, err := definedTypeNodeFromAnchorV01(&definedType)
		if err != nil {
			return nil, fmt.Errorf("failed to convert defined type node: %w", err)
		}
		definedTypes = append(definedTypes, definedTypeNode)
	}

	// Convert errors
	errors := make([]node_types.Node, 0)
	for _, errorDef := range idl.Errors {
		errorNode, err := errorNodeFromAnchorV01(&errorDef)
		if err != nil {
			return nil, fmt.Errorf("failed to convert error node: %w", err)
		}
		errors = append(errors, errorNode)
	}

	// Create the program node
	programNode := node_types.NewConcreteProgramNode(
		idl.Metadata.Name,
		idl.Address,
		node_types.ProgramVersion(idl.Metadata.Version),
	).WithOrigin(node_types.OriginAnchor)

	// Add all nodes to the program
	for _, account := range accounts {
		if acc, ok := account.(node_types.AccountNode); ok {
			programNode.AddAccount(acc)
		}
	}

	for _, instruction := range instructions {
		if inst, ok := instruction.(node_types.InstructionNode); ok {
			programNode.AddInstruction(inst)
		}
	}

	for _, definedType := range definedTypes {
		if dt, ok := definedType.(node_types.DefinedTypeNode); ok {
			programNode.AddDefinedType(dt)
		}
	}

	for _, errorNode := range errors {
		if err, ok := errorNode.(node_types.ErrorNode); ok {
			programNode.AddError(err)
		}
	}

	return programNode, nil
}

// accountNodeFromAnchorV01 converts an Anchor IDL v0.1 account to a Cogoma AccountNode
func accountNodeFromAnchorV01(idl *IdlV01Account, types []IdlV01TypeDef) (node_types.Node, error) {
	// Try to get the type definition from the account itself first (KLend style)
	// If that's not available, look for it in the types section (AMM V3 style)
	var accountType interface{}

	// Check if the account has its type defined directly
	if idl.Type != nil {
		accountType = idl.Type
	} else {
		// Look for the corresponding type definition in the types section
		for _, t := range types {
			if t.Name == idl.Name {
				accountType = t.Type
				break
			}
		}
	}

	if accountType == nil {
		return nil, fmt.Errorf("account type definition not found for account: %s", idl.Name)
	}

	// Convert the type definition to a struct type node
	data, err := typeNodeFromAnchorV01(accountType)
	if err != nil {
		return nil, fmt.Errorf("failed to convert account type to struct: %w", err)
	}

	// Ensure it's a struct type node
	structType, ok := data.(*node_types.StructTypeNode)
	if !ok {
		return nil, fmt.Errorf("account data must be a struct type, got %T", data)
	}

	// Create discriminator field
	// For a fixed-size discriminator, we should use an array of u8 instead of BytesTypeNode
	// This avoids the length prefix that BytesTypeNode expects
	discriminatorType := node_types.NewArrayTypeNode(
		node_types.U8(),
		node_types.NewFixedCountNode(int(len(idl.Discriminator))),
	)
	discriminatorField := node_types.NewStructFieldTypeNode(
		"discriminator",
		discriminatorType,
	)

	// Set default value for discriminator
	discriminatorValue := make([]byte, len(idl.Discriminator))
	for i, b := range idl.Discriminator {
		discriminatorValue[i] = byte(b)
	}
	discriminatorField.DefaultValue = node_types.NewBytesValueNodeFromBytes(discriminatorValue, node_types.Bytes())

	// Add discriminator field to the beginning of the struct
	fields := []*node_types.StructFieldTypeNode{discriminatorField}
	fields = append(fields, structType.Fields...)

	// Create new struct with discriminator field
	newStruct := node_types.NewStructTypeNode(fields...)

	// Create field discriminator
	fieldDiscriminator := node_types.NewFieldDiscriminatorNode("discriminator", 0)

	// Create the account node
	accountNode := node_types.NewConcreteAccountNode(
		string(node_types.ToCamelCase(idl.Name)),
		newStruct,
	).AddDiscriminator(fieldDiscriminator)

	return accountNode, nil
}

// instructionNodeFromAnchorV01 converts an Anchor IDL v0.1 instruction to a Cogoma InstructionNode
func instructionNodeFromAnchorV01(idl *IdlV01Instruction, accountNodes []node_types.Node) (node_types.Node, error) {
	// Parse docs field
	var docs *node_types.Docs
	if len(idl.Docs) > 0 {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", idl.Docs),
		}
	}

	// Convert instruction accounts
	accounts := make([]node_types.InstructionAccountNode, 0)
	for _, account := range idl.Accounts {
		// Try to convert as single account
		if accountMap, ok := account.(map[string]interface{}); ok {
			accountNode, err := instructionAccountNodeFromAnchorV01(accountMap)
			if err != nil {
				return nil, fmt.Errorf("failed to convert instruction account node: %w", err)
			}
			accounts = append(accounts, accountNode)
		}
	}

	// Convert instruction arguments
	arguments := make([]node_types.InstructionArgumentNode, 0)
	for _, arg := range idl.Args {
		argumentNode, err := instructionArgumentNodeFromAnchorV01(&arg)
		if err != nil {
			return nil, fmt.Errorf("failed to convert instruction argument node: %w", err)
		}
		arguments = append(arguments, argumentNode)
	}

	// Convert discriminators
	discriminators := make([]node_types.DiscriminatorNode, 0)
	var rawDiscriminator []byte
	if len(idl.Discriminator) > 0 {
		// Create a field discriminator node
		discriminatorNode := node_types.NewFieldDiscriminatorNode("discriminator", 0)
		discriminators = append(discriminators, discriminatorNode)

		// Convert discriminator ints to bytes
		rawDiscriminator = make([]byte, len(idl.Discriminator))
		for i, b := range idl.Discriminator {
			rawDiscriminator[i] = byte(b)
		}
	}

	// Create the instruction node
	instructionNode := node_types.NewConcreteInstructionNode(
		string(node_types.ToCamelCase(idl.Name)),
	)

	// Set raw discriminator if we have one
	if len(rawDiscriminator) > 0 {
		instructionNode.WithRawDiscriminator(rawDiscriminator)
	}

	// Set docs if we have them
	if docs != nil {
		instructionNode.WithDocs(*docs)
	}

	// Add accounts
	for _, account := range accounts {
		instructionNode.AddAccount(account)
	}

	// Add arguments
	for _, argument := range arguments {
		instructionNode.AddArgument(argument)
	}

	// Add discriminators
	for _, discriminator := range discriminators {
		instructionNode.Discriminators = append(instructionNode.Discriminators, discriminator)
	}

	return instructionNode, nil
}

// instructionAccountNodeFromAnchorV01 converts an Anchor IDL v0.1 instruction account to a Cogoma InstructionAccountNode
func instructionAccountNodeFromAnchorV01(idl map[string]interface{}) (node_types.InstructionAccountNode, error) {
	// Extract fields from JSON data
	name, _ := idl["name"].(string)

	// Handle both "writable"/"signer" (older format) and "isMut"/"isSigner" (newer format)
	isWritable := false
	if writable, ok := idl["writable"].(bool); ok {
		isWritable = writable
	} else if isMut, ok := idl["isMut"].(bool); ok {
		isWritable = isMut
	}

	isSigner := false
	if signer, ok := idl["signer"].(bool); ok {
		isSigner = signer
	} else if isSignerField, ok := idl["isSigner"].(bool); ok {
		isSigner = isSignerField
	}

	// Parse docs field
	var docs *node_types.Docs
	if docsData, ok := idl["docs"].([]interface{}); ok {
		if len(docsData) > 0 {
			// Convert first doc item to string
			if docStr, ok := docsData[0].(string); ok {
				docs = &node_types.Docs{
					Description: docStr,
				}
			}
		}
	}

	// Create the instruction account node
	instructionAccountNode := node_types.NewConcreteInstructionAccountNode(
		string(node_types.ToCamelCase(name)),
	).WithIsWritable(boolToBoolModifier(isWritable)).WithIsSigner(boolToBoolModifier(isSigner))

	// Set docs if we have them
	if docs != nil {
		instructionAccountNode.WithDocs(*docs)
	}

	return instructionAccountNode, nil
}

// instructionArgumentNodeFromAnchorV01 converts an Anchor IDL v0.1 instruction argument to a Cogoma InstructionArgumentNode
func instructionArgumentNodeFromAnchorV01(idl *IdlV01Field) (node_types.InstructionArgumentNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if len(idl.Docs) > 0 {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", idl.Docs),
		}
	}

	// Parse the argument type
	argType, err := typeNodeFromAnchorV01(idl.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to convert argument type: %w", err)
	}

	// Create the instruction argument node
	instructionArgumentNode := node_types.NewConcreteInstructionArgumentNode(
		string(node_types.ToCamelCase(idl.Name)),
		argType,
	)

	// Set docs if we have them
	if docs != nil {
		instructionArgumentNode.WithDocs(*docs)
	}

	return instructionArgumentNode, nil
}

// definedTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 defined type to a Cogoma DefinedTypeNode
func definedTypeNodeFromAnchorV01(idl *IdlV01TypeDef) (node_types.DefinedTypeNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if len(idl.Docs) > 0 {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", idl.Docs),
		}
	}

	// Parse the defined type
	defType, err := typeNodeFromAnchorV01(idl.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to convert defined type: %w", err)
	}

	// Create the defined type node
	definedTypeNode := node_types.NewConcreteDefinedTypeNode(
		string(node_types.ToCamelCase(idl.Name)),
		defType,
	)

	// Set docs if we have them
	if docs != nil {
		definedTypeNode.WithDocs(*docs)
	}

	return definedTypeNode, nil
}

// errorNodeFromAnchorV01 converts an Anchor IDL v0.1 error to a Cogoma ErrorNode
func errorNodeFromAnchorV01(idl *IdlV01ErrorCode) (node_types.ErrorNode, error) {
	var message string
	if idl.Msg != nil {
		message = *idl.Msg
	}

	// Create the error node
	errorNode := node_types.NewConcreteErrorNode(
		string(node_types.ToCamelCase(idl.Name)),
		idl.Code,
		message,
	)

	return errorNode, nil
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
