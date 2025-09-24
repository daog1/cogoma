package node_types

import (
	"encoding/json"
	"fmt"
)

// TupleValueNode represents tuple values with generic item constraints
type TupleValueNode struct {
	BaseValueNode
	Items []ValueNode `json:"items"`
}

func NewTupleValueNode(tupleType TypeNode, items ...ValueNode) *TupleValueNode {
	return &TupleValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindTupleValue},
			},
			valueType: tupleType,
		},
		Items: items,
	}
}

func (t *TupleValueNode) GetValue() interface{} {
	values := make([]interface{}, len(t.Items))
	for i, item := range t.Items {
		values[i] = item.GetValue()
	}
	return values
}

func (t *TupleValueNode) Clone() Node {
	clonedItems := make([]ValueNode, len(t.Items))
	for i, item := range t.Items {
		clonedItems[i] = item.Clone().(ValueNode)
	}
	return NewTupleValueNode(t.valueType, clonedItems...)
}

func (t *TupleValueNode) Validate() error {
	if err := t.BaseValueNode.Validate(); err != nil {
		return err
	}

	for i, item := range t.Items {
		if item == nil {
			return fmt.Errorf("tuple item at index %d cannot be nil", i)
		}

		if err := item.Validate(); err != nil {
			return fmt.Errorf("invalid tuple item at index %d: %w", i, err)
		}
	}

	return nil
}

func (t *TupleValueNode) Children() []Node {
	children := make([]Node, len(t.Items))
	for i, item := range t.Items {
		children[i] = item
	}
	return children
}

func (t *TupleValueNode) AddItem(item ValueNode) *TupleValueNode {
	t.Items = append(t.Items, item)
	return t
}

func (t *TupleValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(t.kind),
		"items": t.Items,
	}
	return json.Marshal(data)
}