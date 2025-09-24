package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// mapTypeNodeFromAnchorV00 handles map types from Anchor IDL v0.0
func mapTypeNodeFromAnchorV00(mapData interface{}, typeMap map[string]interface{}) (node_types.TypeNode, error) {
	if mapSlice, ok := mapData.([]interface{}); ok && len(mapSlice) == 2 {
		// Parse key type
		keyType, err := TypeNodeFromAnchorV00(mapSlice[0])
		if err != nil {
			return nil, fmt.Errorf("failed to parse map key type: %w", err)
		}

		// Parse value type
		valueType, err := TypeNodeFromAnchorV00(mapSlice[1])
		if err != nil {
			return nil, fmt.Errorf("failed to parse map value type: %w", err)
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

		return node_types.NewMapTypeNode(keyType, valueType, countNode), nil
	}

	return nil, fmt.Errorf("invalid map data: %v", mapData)
}