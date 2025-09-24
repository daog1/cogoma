package node_types

import (
	"encoding/json"
	"fmt"
)

// ConstantValueNode represents a constant value with its type and value
type ConstantValueNode struct {
	BaseValueNode
	Type  TypeNode  `json:"type"`
	Value ValueNode `json:"value"`
}

func NewConstantValueNode(valueType TypeNode, value ValueNode) *ConstantValueNode {
	return &ConstantValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindConstantValue},
			},
			valueType: valueType,
		},
		Type:  valueType,
		Value: value,
	}
}

func (c *ConstantValueNode) GetValue() interface{} {
	return c.Value.GetValue()
}

func (c *ConstantValueNode) Clone() Node {
	return NewConstantValueNode(c.Type.Clone().(TypeNode), c.Value.Clone().(ValueNode))
}

func (c *ConstantValueNode) Validate() error {
	if err := c.BaseValueNode.Validate(); err != nil {
		return err
	}

	if c.Type == nil {
		return fmt.Errorf("constant value type cannot be nil")
	}

	if c.Value == nil {
		return fmt.Errorf("constant value cannot be nil")
	}

	if err := c.Type.Validate(); err != nil {
		return fmt.Errorf("invalid constant type: %w", err)
	}

	if err := c.Value.Validate(); err != nil {
		return fmt.Errorf("invalid constant value: %w", err)
	}

	return nil
}

func (c *ConstantValueNode) Children() []Node {
	return []Node{c.Type, c.Value}
}

func (c *ConstantValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(c.kind),
		"type":  c.Type,
		"value": c.Value,
	}
	return json.Marshal(data)
}
