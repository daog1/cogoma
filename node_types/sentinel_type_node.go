package node_types

import (
	"encoding/json"
	"fmt"
)

// SentinelTypeNode represents a type terminated by a sentinel value
type SentinelTypeNode struct {
	BaseTypeNode
	Type     TypeNode           `json:"type"`
	Sentinel *ConstantValueNode `json:"sentinel"`
}

// NewSentinelTypeNode creates a new SentinelTypeNode
func NewSentinelTypeNode(nodeType TypeNode, sentinel *ConstantValueNode) *SentinelTypeNode {
	return &SentinelTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSentinelType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    false, // Sentinel types are not fixed size
				Size:       nil,
			},
		},
		Type:     nodeType,
		Sentinel: sentinel,
	}
}

// Clone creates a deep copy of the SentinelTypeNode
func (s *SentinelTypeNode) Clone() Node {
	return NewSentinelTypeNode(s.Type.Clone().(TypeNode), s.Sentinel.Clone().(*ConstantValueNode))
}

// Validate checks if the SentinelTypeNode is valid
func (s *SentinelTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Type == nil {
		return fmt.Errorf("sentinel type cannot be nil")
	}

	if err := s.Type.Validate(); err != nil {
		return fmt.Errorf("invalid sentinel type: %w", err)
	}

	if s.Sentinel == nil {
		return fmt.Errorf("sentinel value cannot be nil")
	}

	if err := s.Sentinel.Validate(); err != nil {
		return fmt.Errorf("invalid sentinel value: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (s *SentinelTypeNode) Children() []Node {
	return []Node{s.Type, s.Sentinel}
}

// GetType returns the type
func (s *SentinelTypeNode) GetType() TypeNode {
	return s.Type
}

// GetSentinel returns the sentinel value
func (s *SentinelTypeNode) GetSentinel() *ConstantValueNode {
	return s.Sentinel
}

// ToJSON serializes the SentinelTypeNode to JSON
func (s *SentinelTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(s.kind),
		"type":     s.Type,
		"sentinel": s.Sentinel,
	}
	return json.Marshal(data)
}
