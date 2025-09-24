package node_types

import (
	"encoding/json"
	"fmt"
)

// MapTypeNode represents a map type with key-value pairs
type MapTypeNode struct {
	BaseTypeNode
	Key   TypeNode  `json:"key"`
	Value TypeNode  `json:"value"`
	Count CountNode `json:"count"`
}

func NewMapTypeNode(key, value TypeNode, count CountNode) *MapTypeNode {
	var totalSize *int
	isSized := false

	// Calculate size if both key and value are sized and count is fixed
	keyInfo := key.GetTypeInfo()
	valueInfo := value.GetTypeInfo()
	if keyInfo.IsSized && keyInfo.Size != nil && valueInfo.IsSized && valueInfo.Size != nil && count.IsFixedSize() {
		if countValue := count.GetFixedSize(); countValue != nil {
			// Size = (keySize + valueSize) * count
			size := (*keyInfo.Size + *valueInfo.Size) * (*countValue)
			totalSize = &size
			isSized = true
		}
	}

	return &MapTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindMapType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Key:   key,
		Value: value,
		Count: count,
	}
}

// NewMapTypeNodeWithRemainderCount creates a new MapTypeNode with a remainder count node
// This provides backward compatibility with the previous version that didn't have a count parameter
func NewMapTypeNodeWithRemainderCount(key, value TypeNode) *MapTypeNode {
	remainderCount := NewRemainderCountNode()
	return NewMapTypeNode(key, value, remainderCount)
}

func (m *MapTypeNode) Clone() Node {
	return NewMapTypeNode(m.Key.Clone().(TypeNode), m.Value.Clone().(TypeNode), m.Count.Clone().(CountNode))
}

func (m *MapTypeNode) Validate() error {
	if err := m.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if m.Key == nil {
		return fmt.Errorf("map key type cannot be nil")
	}

	if m.Value == nil {
		return fmt.Errorf("map value type cannot be nil")
	}

	if m.Count == nil {
		return fmt.Errorf("map count cannot be nil")
	}

	if err := m.Key.Validate(); err != nil {
		return fmt.Errorf("invalid map key type: %w", err)
	}

	if err := m.Value.Validate(); err != nil {
		return fmt.Errorf("invalid map value type: %w", err)
	}

	if err := m.Count.Validate(); err != nil {
		return fmt.Errorf("invalid map count: %w", err)
	}

	return nil
}

func (m *MapTypeNode) Children() []Node {
	return []Node{m.Key, m.Value, m.Count}
}

func (m *MapTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(m.kind),
		"key":   m.Key,
		"value": m.Value,
		"count": m.Count,
	}
	return json.Marshal(data)
}
