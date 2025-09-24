package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// arrayTypeNodeFromAnchorV00 handles array types from Anchor IDL v0.0
func arrayTypeNodeFromAnchorV00(arrayData interface{}) (node_types.TypeNode, error) {
	if arraySlice, ok := arrayData.([]interface{}); ok && len(arraySlice) == 2 {
		itemType, err := TypeNodeFromAnchorV00(arraySlice[0])
		if err != nil {
			return nil, fmt.Errorf("failed to parse array item type: %w", err)
		}

		// Fixed count based on the second element
		if count, ok := arraySlice[1].(float64); ok {
			countNode := node_types.NewFixedCountNode(int(count))
			return node_types.NewArrayTypeNode(itemType, countNode), nil
		}
	}

	return nil, fmt.Errorf("invalid array data: %v", arrayData)
}

// arrayTypeNodeFromAnchorV00Vec handles vec types from Anchor IDL v0.0
func arrayTypeNodeFromAnchorV00Vec(vecType interface{}, typeMap map[string]interface{}) (node_types.TypeNode, error) {
	itemType, err := TypeNodeFromAnchorV00(vecType)
	if err != nil {
		return nil, fmt.Errorf("failed to parse vec item type: %w", err)
	}

	// Check if size is specified
	if size, exists := typeMap["size"]; exists {
		if sizeStr, ok := size.(string); ok {
			if sizeStr == "remainder" {
				countNode := node_types.NewRemainderCountNode()
				return node_types.NewArrayTypeNode(itemType, countNode), nil
			}
			// Default to prefixed count with specified number type
			numberType := node_types.NewNumberTypeNode(node_types.NumberFormat(sizeStr), node_types.EndiannessLittleEndian)
			countNode := node_types.NewPrefixedCountNode(*numberType)
			return node_types.NewArrayTypeNode(itemType, countNode), nil
		}
	}

	// Default to prefixed count with u32
	numberType := node_types.NewNumberTypeNode(node_types.NumberFormatU32, node_types.EndiannessLittleEndian)
	countNode := node_types.NewPrefixedCountNode(*numberType)
	return node_types.NewArrayTypeNode(itemType, countNode), nil
}