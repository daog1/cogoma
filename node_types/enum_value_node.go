package node_types

import (
	"encoding/json"
	"fmt"
)

// EnumValueNode represents an enum value
type EnumValueNode struct {
	BaseValueNode
	Variant string             `json:"variant"`
	Enum    *DefinedTypeLinkNode `json:"enum"`
	Value   ValueNode          `json:"value,omitempty"`
}

func NewEnumValueNode(enumLink *DefinedTypeLinkNode, variant string, value ValueNode) *EnumValueNode {
	// Convert variant to camelCase
	camelCaseVariant := ToCamelCase(variant)
	
	return &EnumValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: "enumValueNode"},
			},
			valueType: nil, // EnumValueNode doesn't have a specific value type
		},
		Variant: camelCaseVariant,
		Enum:    enumLink,
		Value:   value,
	}
}

func (e *EnumValueNode) GetValue() interface{} {
	if e.Value != nil {
		return e.Value.GetValue()
	}
	return nil
}

func (e *EnumValueNode) Clone() Node {
	clone := NewEnumValueNode(e.Enum, e.Variant, e.Value)
	if e.Value != nil {
		clone.Value = e.Value.Clone().(ValueNode)
	}
	return clone
}

func (e *EnumValueNode) Validate() error {
	if err := e.BaseValueNode.Validate(); err != nil {
		return err
	}

	if e.Variant == "" {
		return fmt.Errorf("enum variant name cannot be empty")
	}

	// Value can be nil for empty variants
	if e.Value != nil {
		if err := e.Value.Validate(); err != nil {
			return fmt.Errorf("invalid enum value: %w", err)
		}
	}

	return nil
}

func (e *EnumValueNode) Children() []Node {
	children := []Node{e.Enum}
	if e.Value != nil {
		children = append(children, e.Value)
	}
	return children
}

func (e *EnumValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(e.kind),
		"variant": e.Variant,
		"enum":    e.Enum,
		"value":   e.Value,
	}
	return json.Marshal(data)
}
