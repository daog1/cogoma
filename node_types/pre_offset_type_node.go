package node_types

import (
	"encoding/json"
	"fmt"
)

// PreOffsetTypeNode represents a type with a pre-offset
type PreOffsetTypeNode struct {
	BaseTypeNode
	Offset   int    `json:"offset"`
	Strategy string `json:"strategy"`
	Type     TypeNode `json:"type"`
}

func NewPreOffsetTypeNode(typ TypeNode, offset int, strategy ...string) *PreOffsetTypeNode {
	// Set default strategy to "relative" if not provided
	strategyValue := "relative"
	if len(strategy) > 0 && strategy[0] != "" {
		strategyValue = strategy[0]
	}

	// PreOffsetTypeNode is not sized as it just adds an offset to another type
	return &PreOffsetTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPreOffsetType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    false, // PreOffsetTypeNode itself doesn't have a fixed size
				Size:       nil,
			},
		},
		Type:     typ,
		Offset:   offset,
		Strategy: strategyValue,
	}
}

func (p *PreOffsetTypeNode) Clone() Node {
	return NewPreOffsetTypeNode(p.Type.Clone().(TypeNode), p.Offset, p.Strategy)
}

func (p *PreOffsetTypeNode) Validate() error {
	if err := p.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if p.Type == nil {
		return fmt.Errorf("pre-offset type cannot be nil")
	}

	if err := p.Type.Validate(); err != nil {
		return fmt.Errorf("invalid pre-offset type: %w", err)
	}

	// Validate strategy
	validStrategies := map[string]bool{
		"absolute": true,
		"padded":   true,
		"relative": true,
	}

	if !validStrategies[p.Strategy] {
		return fmt.Errorf("invalid pre-offset strategy: %s", p.Strategy)
	}

	return nil
}

func (p *PreOffsetTypeNode) Children() []Node {
	return []Node{p.Type}
}

func (p *PreOffsetTypeNode) GetType() TypeNode {
	return p.Type
}

func (p *PreOffsetTypeNode) GetOffset() int {
	return p.Offset
}

func (p *PreOffsetTypeNode) GetStrategy() string {
	return p.Strategy
}

func (p *PreOffsetTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(p.kind),
		"type":     p.Type,
		"offset":   p.Offset,
		"strategy": p.Strategy,
	}
	return json.Marshal(data)
}
