package node_types

import (
	"encoding/json"
	"fmt"
)

// RemainderOptionTypeNode represents an optional type based on remainder data
type RemainderOptionTypeNode struct {
	BaseTypeNode
	Item TypeNode `json:"item"`
}

// NewRemainderOptionTypeNode creates a new RemainderOptionTypeNode
func NewRemainderOptionTypeNode(item TypeNode) *RemainderOptionTypeNode {
	return &RemainderOptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindRemainderOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,  // Options are nullable by definition
				IsSized:    false, // Remainder options are not fixed size
				Size:       nil,
			},
		},
		Item: item,
	}
}

// Clone creates a deep copy of the RemainderOptionTypeNode
func (r *RemainderOptionTypeNode) Clone() Node {
	return NewRemainderOptionTypeNode(r.Item.Clone().(TypeNode))
}

// Validate checks if the RemainderOptionTypeNode is valid
func (r *RemainderOptionTypeNode) Validate() error {
	if err := r.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if r.Item == nil {
		return fmt.Errorf("remainderOption item type cannot be nil")
	}

	if err := r.Item.Validate(); err != nil {
		return fmt.Errorf("invalid remainderOption item type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (r *RemainderOptionTypeNode) Children() []Node {
	return []Node{r.Item}
}

// GetItem returns the item type
func (r *RemainderOptionTypeNode) GetItem() TypeNode {
	return r.Item
}

// ToJSON serializes the RemainderOptionTypeNode to JSON
func (r *RemainderOptionTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(r.kind),
		"item": r.Item,
	}
	return json.Marshal(data)
}
