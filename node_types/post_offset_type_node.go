package node_types

import (
	"encoding/json"
	"fmt"
)

// PostOffsetStrategy represents the strategy for post offset adjustment
type PostOffsetStrategy string

const (
	PostOffsetStrategyAbsolute  PostOffsetStrategy = "absolute"
	PostOffsetStrategyPadded    PostOffsetStrategy = "padded"
	PostOffsetStrategyPreOffset PostOffsetStrategy = "preOffset"
	PostOffsetStrategyRelative  PostOffsetStrategy = "relative"
)

// PostOffsetTypeNode represents a type with post-offset adjustment
type PostOffsetTypeNode struct {
	BaseTypeNode
	Offset   int                `json:"offset"`
	Strategy PostOffsetStrategy `json:"strategy"`
	Type     TypeNode           `json:"type"`
}

// NewPostOffsetTypeNode creates a new PostOffsetTypeNode
func NewPostOffsetTypeNode(typ TypeNode, offset int, strategy ...PostOffsetStrategy) *PostOffsetTypeNode {
	// Set default strategy to "relative" if not provided
	strategyValue := PostOffsetStrategyRelative
	if len(strategy) > 0 {
		strategyValue = strategy[0]
	}

	// PostOffsetTypeNode is not sized as it just modifies another type
	return &PostOffsetTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPostOffsetType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    false, // PostOffsetTypeNode itself doesn't have a fixed size
				Size:       nil,
			},
		},
		Type:     typ,
		Offset:   offset,
		Strategy: strategyValue,
	}
}

// Clone creates a deep copy of the PostOffsetTypeNode
func (p *PostOffsetTypeNode) Clone() Node {
	return NewPostOffsetTypeNode(p.Type.Clone().(TypeNode), p.Offset, p.Strategy)
}

// Validate checks if the PostOffsetTypeNode is valid
func (p *PostOffsetTypeNode) Validate() error {
	if err := p.BaseTypeNode.Validate(); err != nil {
		return err
	}

	// Validate strategy
	validStrategies := map[PostOffsetStrategy]bool{
		PostOffsetStrategyAbsolute:  true,
		PostOffsetStrategyPadded:    true,
		PostOffsetStrategyPreOffset: true,
		PostOffsetStrategyRelative:  true,
	}

	if !validStrategies[p.Strategy] {
		return fmt.Errorf("invalid postOffset strategy: %s", p.Strategy)
	}

	if p.Type == nil {
		return fmt.Errorf("postOffset type cannot be nil")
	}

	if err := p.Type.Validate(); err != nil {
		return fmt.Errorf("invalid postOffset type: %w", err)
	}

	return nil
}

// Children returns the child nodes
func (p *PostOffsetTypeNode) Children() []Node {
	return []Node{p.Type}
}

// GetType returns the type
func (p *PostOffsetTypeNode) GetType() TypeNode {
	return p.Type
}

// GetOffset returns the offset
func (p *PostOffsetTypeNode) GetOffset() int {
	return p.Offset
}

// GetStrategy returns the strategy
func (p *PostOffsetTypeNode) GetStrategy() PostOffsetStrategy {
	return p.Strategy
}

// ToJSON serializes the PostOffsetTypeNode to JSON
func (p *PostOffsetTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(p.kind),
		"type":     p.Type,
		"offset":   p.Offset,
		"strategy": string(p.Strategy),
	}
	return json.Marshal(data)
}
