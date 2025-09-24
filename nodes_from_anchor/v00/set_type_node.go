package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// setTypeNodeFromAnchorV00 handles set types from Anchor IDL v0.0
func setTypeNodeFromAnchorV00(setData interface{}, typeMap map[string]interface{}) (node_types.TypeNode, error) {
	// Parse the inner item type
	itemType, err := TypeNodeFromAnchorV00(setData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse set item type: %w", err)
	}

	// Determine count node based on size specification
	var countNode node_types.CountNode

	if size, exists := typeMap["size"]; exists {
		switch sizeVal := size.(type) {
		case string:
			if sizeVal == "remainder" {
				countNode = node_types.NewRemainderCountNode()
			} else {
				// Default to prefixed count with specified number type
				numberType := node_types.NewNumberTypeNode(node_types.NumberFormat(sizeVal), node_types.EndiannessLittleEndian)
				countNode = node_types.NewPrefixedCountNode(*numberType)
			}
		case float64:
			// Fixed count
			countNode = node_types.NewFixedCountNode(int(sizeVal))
		default:
			// Default to prefixed count with u32
			numberType := node_types.NewNumberTypeNode(node_types.NumberFormatU32, node_types.EndiannessLittleEndian)
			countNode = node_types.NewPrefixedCountNode(*numberType)
		}
	} else {
		// Default to prefixed count with u32
		numberType := node_types.NewNumberTypeNode(node_types.NumberFormatU32, node_types.EndiannessLittleEndian)
		countNode = node_types.NewPrefixedCountNode(*numberType)
	}

	return node_types.NewSetTypeNode(itemType, countNode), nil
}