package node_types

import (
	"encoding/json"
	"fmt"
)

// ConditionalValueNode represents a conditional value based on a condition
type ConditionalValueNode struct {
	BaseJSONNode
	Condition ContextualValueNode `json:"condition"`
	Value     ValueNode           `json:"value,omitempty"`
	IfTrue    interface{}         `json:"ifTrue,omitempty"`  // Can be ContextualValueNode or ValueNode
	IfFalse   interface{}         `json:"ifFalse,omitempty"` // Can be ContextualValueNode or ValueNode
}

// NewConditionalValueNode creates a new ConditionalValueNode
func NewConditionalValueNode(condition ContextualValueNode) *ConditionalValueNode {
	return &ConditionalValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindConditionalValue},
		},
		Condition: condition,
	}
}

// Clone creates a deep copy of the ConditionalValueNode
func (c *ConditionalValueNode) Clone() Node {
	clone := NewConditionalValueNode(c.Condition.Clone().(ContextualValueNode))

	if c.Value != nil {
		clone.Value = c.Value.Clone().(ValueNode)
	}

	// Note: For simplicity, we're not deep cloning IfTrue and IfFalse
	// In a production implementation, you would need to handle the different types
	clone.IfTrue = c.IfTrue
	clone.IfFalse = c.IfFalse

	return clone
}

// Validate checks if the ConditionalValueNode is valid
func (c *ConditionalValueNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Condition == nil {
		return fmt.Errorf("conditional value condition cannot be nil")
	}

	if err := c.Condition.Validate(); err != nil {
		return fmt.Errorf("invalid conditional value condition: %w", err)
	}

	if c.Value != nil {
		if err := c.Value.Validate(); err != nil {
			return fmt.Errorf("invalid conditional value: %w", err)
		}
	}

	// Note: In a production implementation, you would also validate IfTrue and IfFalse
	// based on their actual types

	return nil
}

// Children returns the child nodes
func (c *ConditionalValueNode) Children() []Node {
	children := make([]Node, 0, 3)
	children = append(children, c.Condition)

	if c.Value != nil {
		children = append(children, c.Value)
	}

	// Note: In a production implementation, you would also add IfTrue and IfFalse
	// after validating their types

	return children
}

// GetCondition returns the condition
func (c *ConditionalValueNode) GetCondition() ContextualValueNode {
	return c.Condition
}

// GetValue returns the value
func (c *ConditionalValueNode) GetValue() ValueNode {
	return c.Value
}

// GetIfTrue returns the ifTrue value
func (c *ConditionalValueNode) GetIfTrue() interface{} {
	return c.IfTrue
}

// GetIfFalse returns the ifFalse value
func (c *ConditionalValueNode) GetIfFalse() interface{} {
	return c.IfFalse
}

// WithValue sets the value for the ConditionalValueNode
func (c *ConditionalValueNode) WithValue(value ValueNode) *ConditionalValueNode {
	c.Value = value
	return c
}

// WithIfTrue sets the ifTrue value for the ConditionalValueNode
func (c *ConditionalValueNode) WithIfTrue(ifTrue interface{}) *ConditionalValueNode {
	c.IfTrue = ifTrue
	return c
}

// WithIfFalse sets the ifFalse value for the ConditionalValueNode
func (c *ConditionalValueNode) WithIfFalse(ifFalse interface{}) *ConditionalValueNode {
	c.IfFalse = ifFalse
	return c
}

// ToJSON serializes the ConditionalValueNode to JSON
func (c *ConditionalValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":      string(c.kind),
		"condition": c.Condition,
		"value":     c.Value,
		"ifTrue":    c.IfTrue,
		"ifFalse":   c.IfFalse,
	}
	return json.Marshal(data)
}
