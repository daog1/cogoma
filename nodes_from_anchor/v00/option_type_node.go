package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// optionTypeNodeFromAnchorV00 handles option types from Anchor IDL v0.0
func optionTypeNodeFromAnchorV00(optionData interface{}, typeMap map[string]interface{}) (node_types.TypeNode, error) {
	// Parse the inner item type
	itemType, err := TypeNodeFromAnchorV00(optionData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse option item type: %w", err)
	}

	// Determine default values based on option type
	isCOption := false
	if _, exists := typeMap["coption"]; exists {
		isCOption = true
	}

	// Create option with default configuration
	var optionNode *node_types.OptionTypeNode
	if isCOption {
		// COption is typically fixed
		optionNode = node_types.NewOptionTypeNodeWithFixed(itemType, true)
	} else {
		optionNode = node_types.NewOptionTypeNode(itemType)
	}

	// Set fixed flag if specified
	if fixed, exists := typeMap["fixed"]; exists {
		if fixedBool, ok := fixed.(bool); ok {
			optionNode = node_types.NewOptionTypeNodeWithFixedAndPrefix(itemType, fixedBool, optionNode.Prefix)
		}
	}

	// Set prefix if specified
	if prefix, exists := typeMap["prefix"]; exists {
		if prefixStr, ok := prefix.(string); ok {
			numberType := node_types.NewNumberTypeNode(node_types.NumberFormat(prefixStr), node_types.EndiannessLittleEndian)
			optionNode = node_types.NewOptionTypeNodeWithPrefix(itemType, *numberType)
		}
	} else {
		// Set default prefix based on option type if not already set
		if optionNode.Prefix.Format == "" {
			var defaultPrefix string
			if isCOption {
				defaultPrefix = "u32" // COption typically uses u32 prefix
			} else {
				defaultPrefix = "u8" // Regular option typically uses u8 prefix
			}
			numberType := node_types.NewNumberTypeNode(node_types.NumberFormat(defaultPrefix), node_types.EndiannessLittleEndian)
			optionNode = node_types.NewOptionTypeNodeWithPrefix(itemType, *numberType)
		}
	}

	return optionNode, nil
}