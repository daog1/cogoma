package node_types

import (
	"encoding/json"
	"fmt"
)

// SizePrefixTypeNode represents a size prefix type
type SizePrefixTypeNode struct {
	BaseTypeNode
	Typ    TypeNode `json:"type"`
	Prefix TypeNode `json:"prefix"` // NumberTypeNode typically
}

// NewSizePrefixTypeNode creates a new size prefix type node
func NewSizePrefixTypeNode(typ, prefix TypeNode) *SizePrefixTypeNode {
	// Calculate type info
	var totalSize *int
	isSized := false

	// Size prefix types are sized if both inner type and prefix are sized
	if typ != nil && prefix != nil {
		typInfo := typ.GetTypeInfo()
		prefixInfo := prefix.GetTypeInfo()
		if typInfo.IsSized && typInfo.Size != nil && prefixInfo.IsSized && prefixInfo.Size != nil {
			size := *typInfo.Size + *prefixInfo.Size
			totalSize = &size
			isSized = true
		}
	}

	return &SizePrefixTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSizePrefixType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Typ:    typ,
		Prefix: prefix,
	}
}

// Type returns the inner type
func (s *SizePrefixTypeNode) Type() TypeNode {
	return s.Typ
}

// SetType sets the inner type
func (s *SizePrefixTypeNode) SetType(typ TypeNode) {
	s.Typ = typ
}

// GetPrefix returns the prefix type
func (s *SizePrefixTypeNode) GetPrefix() TypeNode {
	return s.Prefix
}

// SetPrefix sets the prefix type
func (s *SizePrefixTypeNode) SetPrefix(prefix TypeNode) {
	s.Prefix = prefix
}

// Validate performs validation on the size prefix type node
func (s *SizePrefixTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Typ == nil {
		return fmt.Errorf("size prefix type inner type cannot be nil")
	}

	if s.Prefix == nil {
		return fmt.Errorf("size prefix type prefix cannot be nil")
	}

	if err := s.Typ.Validate(); err != nil {
		return fmt.Errorf("size prefix type inner type validation failed: %w", err)
	}

	if err := s.Prefix.Validate(); err != nil {
		return fmt.Errorf("size prefix type prefix validation failed: %w", err)
	}

	return nil
}

// Clone creates a deep copy of the size prefix type node
func (s *SizePrefixTypeNode) Clone() Node {
	clone := NewSizePrefixTypeNode(
		s.Typ.Clone().(TypeNode),
		s.Prefix.Clone().(TypeNode),
	)
	return clone
}

// Children returns the child nodes
func (s *SizePrefixTypeNode) Children() []Node {
	return []Node{s.Typ, s.Prefix}
}

// ToJSON marshals the size prefix type node to JSON
func (s *SizePrefixTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(s.kind),
		"type":   s.Typ,
		"prefix": s.Prefix,
	}
	return json.Marshal(data)
}
