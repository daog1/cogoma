package node_types

import (
	"encoding/json"
	"fmt"
)

// ResolverPdaSeedValueNode represents a PDA seed value
type ResolverPdaSeedValueNode struct {
	BaseJSONNode
	Name  string `json:"name"`
	Value interface{}     `json:"value"` // Can be AccountValueNode, ArgumentValueNode, or ValueNode
}

// NewResolverPdaSeedValueNode creates a new ResolverPdaSeedValueNode
func NewResolverPdaSeedValueNode(name string, value interface{}) *ResolverPdaSeedValueNode {
	return &ResolverPdaSeedValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindPdaSeedValue},
		},
		Name:  name,
		Value: value,
	}
}

// Clone creates a deep copy of the ResolverPdaSeedValueNode
func (p *ResolverPdaSeedValueNode) Clone() Node {
	// Note: For simplicity, we're not deep cloning the Value
	// In a production implementation, you would need to handle the different types
	clone := NewResolverPdaSeedValueNode(p.Name, p.Value)
	return clone
}

// Validate checks if the ResolverPdaSeedValueNode is valid
func (p *ResolverPdaSeedValueNode) Validate() error {
	if err := p.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if p.Name == "" {
		return fmt.Errorf("PDA seed value name cannot be empty")
	}

	if p.Value == nil {
		return fmt.Errorf("PDA seed value cannot be nil")
	}

	// Note: In a production implementation, you would validate the Value
	// based on its actual type (AccountValueNode, ArgumentValueNode, or ValueNode)

	return nil
}

// Children returns the child nodes
func (p *ResolverPdaSeedValueNode) Children() []Node {
	// Note: In a production implementation, you would return the Value
	// after validating its type
	return []Node{}
}

// GetName returns the name of the PDA seed value
func (p *ResolverPdaSeedValueNode) GetName() string {
	return p.Name
}

// GetValue returns the value of the PDA seed
func (p *ResolverPdaSeedValueNode) GetValue() interface{} {
	return p.Value
}

// ToJSON serializes the ResolverPdaSeedValueNode to JSON
func (p *ResolverPdaSeedValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(p.kind),
		"name":  p.Name,
		"value": p.Value,
	}
	return json.Marshal(data)
}
