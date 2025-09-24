package node_types

import (
	"encoding/json"
	"fmt"
)

// ZeroableOptionTypeNode represents an optional type that can be zeroed
type ZeroableOptionTypeNode struct {
	BaseTypeNode
	Item      TypeNode           `json:"item"`
	ZeroValue *ConstantValueNode `json:"zeroValue,omitempty"`
}

// NewZeroableOptionTypeNode creates a new ZeroableOptionTypeNode
func NewZeroableOptionTypeNode(item TypeNode) *ZeroableOptionTypeNode {
	return &ZeroableOptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindZeroableOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,  // Zeroable options are nullable by definition
				IsSized:    false, // Zeroable options are not fixed size
				Size:       nil,
			},
		},
		Item: item,
	}
}

// NewZeroableOptionTypeNodeWithZeroValue creates a new ZeroableOptionTypeNode with a zero value
func NewZeroableOptionTypeNodeWithZeroValue(item TypeNode, zeroValue *ConstantValueNode) *ZeroableOptionTypeNode {
	return &ZeroableOptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindZeroableOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,  // Zeroable options are nullable by definition
				IsSized:    false, // Zeroable options are not fixed size
				Size:       nil,
			},
		},
		Item:      item,
		ZeroValue: zeroValue,
	}
}

// Clone creates a deep copy of the ZeroableOptionTypeNode
func (z *ZeroableOptionTypeNode) Clone() Node {
	clone := NewZeroableOptionTypeNode(z.Item.Clone().(TypeNode))
	if z.ZeroValue != nil {
		zeroValueClone := z.ZeroValue.Clone().(*ConstantValueNode)
		clone.ZeroValue = zeroValueClone
	}
	return clone
}

// Validate checks if the ZeroableOptionTypeNode is valid
func (z *ZeroableOptionTypeNode) Validate() error {
	if err := z.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if z.Item == nil {
		return fmt.Errorf("zeroableOption item type cannot be nil")
	}

	if err := z.Item.Validate(); err != nil {
		return fmt.Errorf("invalid zeroableOption item type: %w", err)
	}

	if z.ZeroValue != nil {
		if err := z.ZeroValue.Validate(); err != nil {
			return fmt.Errorf("invalid zeroableOption zero value: %w", err)
		}
	}

	return nil
}

// Children returns the child nodes
func (z *ZeroableOptionTypeNode) Children() []Node {
	if z.ZeroValue != nil {
		return []Node{z.Item, z.ZeroValue}
	}
	return []Node{z.Item}
}

// GetItem returns the item type
func (z *ZeroableOptionTypeNode) GetItem() TypeNode {
	return z.Item
}

// GetZeroValue returns the zero value
func (z *ZeroableOptionTypeNode) GetZeroValue() *ConstantValueNode {
	return z.ZeroValue
}

// WithZeroValue sets the zero value for the ZeroableOptionTypeNode
func (z *ZeroableOptionTypeNode) WithZeroValue(zeroValue *ConstantValueNode) *ZeroableOptionTypeNode {
	z.ZeroValue = zeroValue
	return z
}

// ToJSON serializes the ZeroableOptionTypeNode to JSON
func (z *ZeroableOptionTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":      string(z.kind),
		"item":      z.Item,
		"zeroValue": z.ZeroValue,
	}
	return json.Marshal(data)
}
