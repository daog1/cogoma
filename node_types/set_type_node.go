package node_types

import (
	"encoding/json"
	"fmt"
)

// SetTypeNode represents a set type with item type and count
type SetTypeNode struct {
	BaseTypeNode
	Item  TypeNode  `json:"item"`
	Count CountNode `json:"count"`
}

func NewSetTypeNode(item TypeNode, count CountNode) *SetTypeNode {
	var totalSize *int
	isSized := false

	// Calculate size if both item is sized and count is fixed
	itemInfo := item.GetTypeInfo()
	if itemInfo.IsSized && itemInfo.Size != nil && count.IsFixedSize() {
		if countValue := count.GetFixedSize(); countValue != nil {
			// Size = itemSize * count
			size := (*itemInfo.Size) * (*countValue)
			totalSize = &size
			isSized = true
		}
	}

	return &SetTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSetType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Item:  item,
		Count: count,
	}
}

// NewSetTypeNodeWithRemainderCount creates a new SetTypeNode with a remainder count node
// This provides backward compatibility with the previous version that didn't have a count parameter
func NewSetTypeNodeWithRemainderCount(item TypeNode) *SetTypeNode {
	remainderCount := NewRemainderCountNode()
	return NewSetTypeNode(item, remainderCount)
}

func (s *SetTypeNode) Clone() Node {
	return NewSetTypeNode(s.Item.Clone().(TypeNode), s.Count.Clone().(CountNode))
}

func (s *SetTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Item == nil {
		return fmt.Errorf("set item type cannot be nil")
	}

	if s.Count == nil {
		return fmt.Errorf("set count cannot be nil")
	}

	if err := s.Item.Validate(); err != nil {
		return fmt.Errorf("invalid set item type: %w", err)
	}

	if err := s.Count.Validate(); err != nil {
		return fmt.Errorf("invalid set count: %w", err)
	}

	return nil
}

func (s *SetTypeNode) Children() []Node {
	return []Node{s.Item, s.Count}
}

func (s *SetTypeNode) GetItem() TypeNode {
	return s.Item
}

func (s *SetTypeNode) GetCount() CountNode {
	return s.Count
}

func (s *SetTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(s.kind),
		"item":  s.Item,
		"count": s.Count,
	}
	return json.Marshal(data)
}
