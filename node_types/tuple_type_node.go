package node_types

import (
	"encoding/json"
	"fmt"
)

// TupleTypeNode represents a tuple type with ordered items
type TupleTypeNode struct {
	BaseTypeNode
	Items []TypeNode `json:"items"`
}

func NewTupleTypeNode(items ...TypeNode) *TupleTypeNode {
	var totalSize *int
	isSized := true

	// Calculate total size if all items are sized
	if len(items) > 0 {
		size := 0
		for _, item := range items {
			itemInfo := item.GetTypeInfo()
			if !itemInfo.IsSized || itemInfo.Size == nil {
				isSized = false
				totalSize = nil
				break
			}
			size += *itemInfo.Size
		}
		if isSized {
			totalSize = &size
		}
	} else {
		isSized = true
		zero := 0
		totalSize = &zero
	}

	return &TupleTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindTupleType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Items: items,
	}
}

func (t *TupleTypeNode) Clone() Node {
	clonedItems := make([]TypeNode, len(t.Items))
	for i, item := range t.Items {
		clonedItems[i] = item.Clone().(TypeNode)
	}
	return NewTupleTypeNode(clonedItems...)
}

func (t *TupleTypeNode) Validate() error {
	if err := t.BaseTypeNode.Validate(); err != nil {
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

func (t *TupleTypeNode) Children() []Node {
	children := make([]Node, len(t.Items))
	for i, item := range t.Items {
		children[i] = item
	}
	return children
}

func (t *TupleTypeNode) AddItem(item TypeNode) *TupleTypeNode {
	t.Items = append(t.Items, item)
	return t
}

func (t *TupleTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(t.kind),
		"items": t.Items,
	}
	return json.Marshal(data)
}
