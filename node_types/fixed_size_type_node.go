package node_types

import (
	"encoding/json"
	"fmt"
)

// FixedSizeTypeNode represents a wrapper for a type with a fixed size
type FixedSizeTypeNode struct {
	BaseTypeNode
	Size int      `json:"size"`
	Type TypeNode `json:"type"`
}

// NewFixedSizeTypeNode creates a new FixedSizeTypeNode
func NewFixedSizeTypeNode(size int, nodeType TypeNode) *FixedSizeTypeNode {
	return &FixedSizeTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindFixedSizeType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &size,
			},
		},
		Size: size,
		Type: nodeType,
	}
}

// Clone creates a deep copy of the FixedSizeTypeNode
func (f *FixedSizeTypeNode) Clone() Node {
	return NewFixedSizeTypeNode(f.Size, f.Type.Clone().(TypeNode))
}

// Validate checks if the FixedSizeTypeNode is valid
func (f *FixedSizeTypeNode) Validate() error {
	if err := f.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if f.Size < 0 {
		return fmt.Errorf("fixedSize type size must be non-negative: %d", f.Size)
	}

	if f.Type == nil {
		return fmt.Errorf("fixedSize type cannot be nil")
	}

	if err := f.Type.Validate(); err != nil {
		return fmt.Errorf("invalid fixedSize type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (f *FixedSizeTypeNode) Children() []Node {
	return []Node{f.Type}
}

// ToJSON serializes the FixedSizeTypeNode to JSON
func (f *FixedSizeTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(f.kind),
		"size": f.Size,
		"type": f.Type,
	}
	return json.Marshal(data)
}
