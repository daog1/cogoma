package node_types

import (
	"encoding/json"
	"fmt"
)

// DateTimeTypeNode represents a date/time type with a specific format
type DateTimeTypeNode struct {
	BaseTypeNode
	Number *NumberTypeNode `json:"number"`
}

// NewDateTimeTypeNode creates a new DateTimeTypeNode
func NewDateTimeTypeNode(number *NumberTypeNode) *DateTimeTypeNode {
	// Calculate size based on the underlying number type
	var totalSize *int
	isSized := false
	numberInfo := number.GetTypeInfo()
	if numberInfo.IsSized && numberInfo.Size != nil {
		totalSize = numberInfo.Size
		isSized = true
	}

	return &DateTimeTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindDateTimeType},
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

// Clone creates a deep copy of the DateTimeTypeNode
func (d *DateTimeTypeNode) Clone() Node {
	return NewDateTimeTypeNode(d.Number.Clone().(*NumberTypeNode))
}

// Validate checks if the DateTimeTypeNode is valid
func (d *DateTimeTypeNode) Validate() error {
	if err := d.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if d.Number == nil {
		return fmt.Errorf("dateTime number type cannot be nil")
	}

	if err := d.Number.Validate(); err != nil {
		return fmt.Errorf("invalid dateTime number type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (d *DateTimeTypeNode) Children() []Node {
	return []Node{d.Number}
}

// ToJSON serializes the DateTimeTypeNode to JSON
func (d *DateTimeTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(d.kind),
		"number": d.Number,
	}
	return json.Marshal(data)
}
