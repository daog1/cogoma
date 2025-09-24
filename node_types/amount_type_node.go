package node_types

import (
	"encoding/json"
	"fmt"
)

// AmountTypeNode represents a financial amount type with decimals and unit information
type AmountTypeNode struct {
	BaseTypeNode
	Decimals int             `json:"decimals"`
	Unit     *string         `json:"unit,omitempty"`
	Number   *NumberTypeNode `json:"number"`
}

// NewAmountTypeNode creates a new AmountTypeNode
func NewAmountTypeNode(decimals int, number *NumberTypeNode) *AmountTypeNode {
	// Calculate size based on the underlying number type
	var totalSize *int
	isSized := false
	numberInfo := number.GetTypeInfo()
	if numberInfo.IsSized && numberInfo.Size != nil {
		totalSize = numberInfo.Size
		isSized = true
	}

	return &AmountTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindAmountType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Decimals: decimals,
		Number:   number,
	}
}

// NewAmountTypeNodeWithUnit creates a new AmountTypeNode with a unit
func NewAmountTypeNodeWithUnit(decimals int, unit string, number *NumberTypeNode) *AmountTypeNode {
	amountNode := NewAmountTypeNode(decimals, number)
	amountNode.Unit = &unit
	return amountNode
}

// Clone creates a deep copy of the AmountTypeNode
func (a *AmountTypeNode) Clone() Node {
	clone := NewAmountTypeNode(a.Decimals, a.Number.Clone().(*NumberTypeNode))
	if a.Unit != nil {
		unit := *a.Unit
		clone.Unit = &unit
	}
	return clone
}

// Validate checks if the AmountTypeNode is valid
func (a *AmountTypeNode) Validate() error {
	if err := a.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if a.Decimals < 0 {
		return fmt.Errorf("amount decimals must be non-negative: %d", a.Decimals)
	}

	if a.Number == nil {
		return fmt.Errorf("amount number type cannot be nil")
	}

	if err := a.Number.Validate(); err != nil {
		return fmt.Errorf("invalid amount number type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (a *AmountTypeNode) Children() []Node {
	return []Node{a.Number}
}

// ToJSON serializes the AmountTypeNode to JSON
func (a *AmountTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(a.kind),
		"decimals": a.Decimals,
		"unit":     a.Unit,
		"number":   a.Number,
	}
	return json.Marshal(data)
}
