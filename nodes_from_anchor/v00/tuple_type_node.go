package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// tupleTypeNodeFromAnchorV00 handles tuple types from Anchor IDL v0.0
func tupleTypeNodeFromAnchorV00(tupleSlice []interface{}) (node_types.TypeNode, error) {
	items := make([]node_types.TypeNode, 0, len(tupleSlice))

	for _, itemData := range tupleSlice {
		itemType, err := TypeNodeFromAnchorV00(itemData)
		if err != nil {
			return nil, fmt.Errorf("failed to parse tuple item type: %w", err)
		}
		items = append(items, itemType)
	}

	return node_types.NewTupleTypeNode(items...), nil
}