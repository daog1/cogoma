package node_types

import (
	"encoding/json"
	"fmt"
)

// SetValueNode represents a set value
type SetValueNode struct {
	BaseValueNode
	Items []ValueNode `json:"items"`
}

func NewSetValueNode(setType TypeNode, items ...ValueNode) *SetValueNode {
	return &SetValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: "setValueNode"},
			},
			valueType: setType,
		},
		Items: items,
	}
}

func (s *SetValueNode) GetValue() interface{} {
	values := make([]interface{}, len(s.Items))
	for i, item := range s.Items {
		values[i] = item.GetValue()
	}
	return values
}

func (s *SetValueNode) Clone() Node {
	clonedItems := make([]ValueNode, len(s.Items))
	for i, item := range s.Items {
		clonedItems[i] = item.Clone().(ValueNode)
	}
	return NewSetValueNode(s.valueType, clonedItems...)
}

func (s *SetValueNode) Validate() error {
	if err := s.BaseValueNode.Validate(); err != nil {
		return err
	}

	for i, item := range s.Items {
		if item == nil {
			return fmt.Errorf("set item at index %d cannot be nil", i)
		}
		if err := item.Validate(); err != nil {
			return fmt.Errorf("invalid set item at index %d: %w", i, err)
		}
	}

	return nil
}

func (s *SetValueNode) Children() []Node {
	children := make([]Node, len(s.Items))
	for i, item := range s.Items {
		children[i] = item
	}
	return children
}

func (s *SetValueNode) AddItem(item ValueNode) *SetValueNode {
	s.Items = append(s.Items, item)
	return s
}

func (s *SetValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(s.kind),
		"items": s.Items,
	}
	return json.Marshal(data)
}
