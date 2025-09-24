package v00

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

// RootNodeFromAnchorV00 converts an Anchor IDL v0.0 to a Cogoma RootNode
func RootNodeFromAnchorV00(idl []byte) (*node_types.RootNode, error) {
	var program IdlV00
	if err := sonic.Unmarshal(idl, &program); err != nil {
		return nil, fmt.Errorf("failed to unmarshal IDL: %w", err)
	}

	programNode, err := programNodeFromAnchorV00(&program)
	if err != nil {
		return nil, fmt.Errorf("failed to convert program node: %w", err)
	}

	// Create the root node
	rootNode := node_types.NewRootNode(programNode)

	return rootNode, nil
}

// programNodeFromAnchorV00 converts an Anchor IDL v0.0 program to a Cogoma ProgramNode
func programNodeFromAnchorV00(idl *IdlV00) (node_types.ProgramNode, error) {
	// Extract origin from metadata
	origin := "anchor"
	if metadata, ok := idl.Metadata.(map[string]interface{}); ok {
		if originStr, ok := metadata["origin"].(string); ok {
			origin = originStr
		}
	}

	// Extract address from metadata
	address := ""
	if metadata, ok := idl.Metadata.(map[string]interface{}); ok {
		if addrStr, ok := metadata["address"].(string); ok {
			address = addrStr
		}
	}

	// Convert accounts
	accounts := make([]node_types.Node, 0)
	if idl.Accounts != nil {
		for _, account := range idl.Accounts {
			accountNode, err := accountNodeFromAnchorV00(&account, origin)
			if err != nil {
				return nil, fmt.Errorf("failed to convert account node: %w", err)
			}
			accounts = append(accounts, accountNode)
		}
	}

	// Convert instructions
	instructions := make([]node_types.Node, 0)
	for _, instruction := range idl.Instructions {
		instructionNode, err := instructionNodeFromAnchorV00(&instruction, origin)
		if err != nil {
			return nil, fmt.Errorf("failed to convert instruction node: %w", err)
		}
		instructions = append(instructions, instructionNode)
	}

	// Convert defined types
	definedTypes := make([]node_types.Node, 0)
	if idl.Types != nil {
		for _, definedType := range idl.Types {
			definedTypeNode, err := definedTypeNodeFromAnchorV00(&definedType)
			if err != nil {
				return nil, fmt.Errorf("failed to convert defined type node: %w", err)
			}
			definedTypes = append(definedTypes, definedTypeNode)
		}
	}

	// Convert PDAs (accounts with seeds)
	pdas := make([]node_types.Node, 0)
	for _, account := range idl.Accounts {
		if account.Seeds != nil && len(*account.Seeds) > 0 {
			pdaNode, err := pdaNodeFromAnchorV00(&account)
			if err != nil {
				return nil, fmt.Errorf("failed to convert PDA node: %w", err)
			}
			pdas = append(pdas, pdaNode)
		}
	}

	// Convert errors
	errors := make([]node_types.Node, 0)
	if idl.Errors != nil {
		for _, errorDef := range idl.Errors {
			errorNode, err := errorNodeFromAnchorV00(&errorDef)
			if err != nil {
				return nil, fmt.Errorf("failed to convert error node: %w", err)
			}
			errors = append(errors, errorNode)
		}
	}

	// Create the program node
	programNode := node_types.NewConcreteProgramNode(
		idl.Name,
		address,
		node_types.ProgramVersion(idl.Version),
	).WithOrigin(node_types.Origin(origin))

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

	for _, pda := range pdas {
		if p, ok := pda.(node_types.PdaNode); ok {
			programNode.AddPda(p)
		}
	}

	for _, errorNode := range errors {
		if err, ok := errorNode.(node_types.ErrorNode); ok {
			programNode.AddError(err)
		}
	}

	return programNode, nil
}

// accountNodeFromAnchorV00 converts an Anchor IDL v0.0 account to a Cogoma AccountNode
func accountNodeFromAnchorV00(idl *IdlV00AccountDef, origin string) (node_types.AccountNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", *idl.Docs),
		}
	}

	// Convert the type definition to a struct type node
	var data node_types.TypeNode
	if idl.Type.Kind == "struct" {
		structNode := node_types.NewStructTypeNode()

		// Convert fields
		for _, field := range idl.Type.Fields {
			fieldType, err := TypeNodeFromAnchorV00(field.Type)
			if err != nil {
				return nil, fmt.Errorf("failed to convert field type: %w", err)
			}

			fieldNode := node_types.NewStructFieldTypeNode(
				node_types.ToCamelCase(field.Name),
				fieldType,
			)
			structNode.AddField(fieldNode)
		}

		data = structNode
	}

	accountNode := node_types.NewConcreteAccountNode(
		string(node_types.ToCamelCase(idl.Name)),
		data,
	)

	if docs != nil {
		accountNode.WithDocs(*docs)
	}

	return accountNode, nil
}

// instructionNodeFromAnchorV00 converts an Anchor IDL v0.0 instruction to a Cogoma InstructionNode
func instructionNodeFromAnchorV00(idl *IdlV00Instruction, origin string) (node_types.InstructionNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", idl.Docs),
		}
	}

	// Convert instruction accounts
	accounts := make([]node_types.Node, 0)
	for _, account := range idl.Accounts {
		// Try to convert as single account
		if accountMap, ok := account.(map[string]interface{}); ok {
			accountNode, err := instructionAccountNodeFromAnchorV00(accountMap)
			if err != nil {
				return nil, fmt.Errorf("failed to convert instruction account node: %w", err)
			}
			accounts = append(accounts, accountNode)
		}
	}

	// Convert instruction arguments
	arguments := make([]node_types.Node, 0)
	for _, arg := range idl.Args {
		argumentNode, err := instructionArgumentNodeFromAnchorV00(&arg)
		if err != nil {
			return nil, fmt.Errorf("failed to convert instruction argument node: %w", err)
		}
		arguments = append(arguments, argumentNode)
	}

	instructionNode := node_types.NewConcreteInstructionNode(
		string(node_types.ToCamelCase(idl.Name)),
	)

	if docs != nil {
		instructionNode.WithDocs(*docs)
	}

	for _, account := range accounts {
		if acc, ok := account.(node_types.InstructionAccountNode); ok {
			instructionNode.AddAccount(acc)
		}
	}

	for _, argument := range arguments {
		if arg, ok := argument.(node_types.InstructionArgumentNode); ok {
			instructionNode.AddArgument(arg)
		}
	}

	return instructionNode, nil
}

// instructionAccountNodeFromAnchorV00 converts an Anchor IDL v0.0 instruction account to a Cogoma InstructionAccountNode
func instructionAccountNodeFromAnchorV00(idl map[string]interface{}) (node_types.InstructionAccountNode, error) {
	// Extract fields from JSON data
	name, _ := idl["name"].(string)

	isWritable, _ := idl["isMut"].(bool)
	isSigner, _ := idl["isSigner"].(bool)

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

	instructionAccountNode := node_types.NewConcreteInstructionAccountNode(
		string(node_types.ToCamelCase(name)),
	).WithIsWritable(boolToBoolModifier(isWritable)).WithIsSigner(boolToBoolModifier(isSigner))

	if docs != nil {
		instructionAccountNode.WithDocs(*docs)
	}

	return instructionAccountNode, nil
}

// instructionArgumentNodeFromAnchorV00 converts an Anchor IDL v0.0 instruction argument to a Cogoma InstructionArgumentNode
func instructionArgumentNodeFromAnchorV00(idl *IdlV00Field) (node_types.InstructionArgumentNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", *idl.Docs),
		}
	}

	// Parse the argument type
	argType, err := TypeNodeFromAnchorV00(idl.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to convert argument type: %w", err)
	}

	instructionArgumentNode := node_types.NewConcreteInstructionArgumentNode(
		string(node_types.ToCamelCase(idl.Name)),
		argType,
	)

	if docs != nil {
		instructionArgumentNode.WithDocs(*docs)
	}

	return instructionArgumentNode, nil
}

// definedTypeNodeFromAnchorV00 converts an Anchor IDL v0.0 defined type to a Cogoma DefinedTypeNode
func definedTypeNodeFromAnchorV00(idl *IdlV00TypeDef) (node_types.DefinedTypeNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", *idl.Docs),
		}
	}

	// Parse the defined type
	defType, err := TypeNodeFromAnchorV00(idl.Type)
	if err != nil {
		return nil, fmt.Errorf("failed to convert defined type: %w", err)
	}

	definedTypeNode := node_types.NewConcreteDefinedTypeNode(
		string(node_types.ToCamelCase(idl.Name)),
		defType,
	)

	if docs != nil {
		definedTypeNode.WithDocs(*docs)
	}

	return definedTypeNode, nil
}

// pdaNodeFromAnchorV00 converts an Anchor IDL v0.0 account with seeds to a Cogoma PdaNode
func pdaNodeFromAnchorV00(idl *IdlV00AccountDef) (node_types.PdaNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", *idl.Docs),
		}
	}

	// Convert seeds
	seeds := make([]node_types.Node, 0)
	if idl.Seeds != nil {
		for _, seed := range *idl.Seeds {
			seedNode, err := pdaSeedNodeFromAnchorV00(seed)
			if err != nil {
				return nil, fmt.Errorf("failed to convert PDA seed node: %w", err)
			}
			seeds = append(seeds, seedNode)
		}
	}

	pdaNode := node_types.NewConcretePdaNode(
		string(node_types.ToCamelCase(idl.Name)),
	)

	if docs != nil {
		pdaNode.WithDocs(*docs)
	}

	for _, seed := range seeds {
		if s, ok := seed.(node_types.PdaSeedNode); ok {
			pdaNode.AddSeed(s)
		}
	}

	return pdaNode, nil
}

// pdaSeedNodeFromAnchorV00 converts an Anchor IDL v0.0 seed to a Cogoma PdaSeedNode
func pdaSeedNodeFromAnchorV00(idl interface{}) (node_types.Node, error) {
	// For now, we'll create a basic variable PDA seed node
	// A full implementation would handle all seed node types
	name := node_types.ToCamelCase("unknown")
	return node_types.NewVariablePdaSeedNode(name, node_types.Utf8String()), nil
}

// errorNodeFromAnchorV00 converts an Anchor IDL v0.0 error to a Cogoma ErrorNode
func errorNodeFromAnchorV00(idl *IdlV00ErrorCode) (node_types.ErrorNode, error) {
	// Parse docs field
	var docs *node_types.Docs
	if idl.Docs != nil {
		docs = &node_types.Docs{
			Description: fmt.Sprintf("%v", *idl.Docs),
		}
	}

	var message string
	if idl.Msg != nil {
		message = *idl.Msg
	}

	errorNode := node_types.NewConcreteErrorNode(
		string(node_types.ToCamelCase(idl.Name)),
		idl.Code,
		message,
	)

	if docs != nil {
		errorNode.WithDocs(*docs)
	}

	return errorNode, nil
}
