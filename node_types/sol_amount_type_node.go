package node_types

import (
	"encoding/json"
	"fmt"
)

// SolAmountTypeNode represents a SOL cryptocurrency amount type
type SolAmountTypeNode struct {
	BaseTypeNode
	Number *NumberTypeNode `json:"number"`
}

// NewSolAmountTypeNode creates a new SolAmountTypeNode
func NewSolAmountTypeNode(number *NumberTypeNode) *SolAmountTypeNode {
	// Calculate size based on the underlying number type
	var totalSize *int
	isSized := false
	numberInfo := number.GetTypeInfo()
	if numberInfo.IsSized && numberInfo.Size != nil {
		totalSize = numberInfo.Size
		isSized = true
	}

	return &SolAmountTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSolAmountType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Number: number,
	}
}

// Clone creates a deep copy of the SolAmountTypeNode
func (s *SolAmountTypeNode) Clone() Node {
	return NewSolAmountTypeNode(s.Number.Clone().(*NumberTypeNode))
}

// Validate checks if the SolAmountTypeNode is valid
func (s *SolAmountTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Number == nil {
		return fmt.Errorf("solAmount number type cannot be nil")
	}

	if err := s.Number.Validate(); err != nil {
		return fmt.Errorf("invalid solAmount number type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (s *SolAmountTypeNode) Children() []Node {
	return []Node{s.Number}
}

// ToJSON serializes the SolAmountTypeNode to JSON
func (s *SolAmountTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(s.kind),
		"number": s.Number,
	}
	return json.Marshal(data)
}
