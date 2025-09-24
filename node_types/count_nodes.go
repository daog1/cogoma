package node_types

import (
	"encoding/json"
	"fmt"
)

// PrefixedCountNode represents a count that's prefixed with its size
type PrefixedCountNode struct {
	BaseNode
	Prefix NumberTypeNode `json:"prefix"`
}

func NewPrefixedCountNode(prefix NumberTypeNode) *PrefixedCountNode {
	return &PrefixedCountNode{
		BaseNode: BaseNode{kind: NodeKindPrefixedCountNode},
		Prefix:   prefix,
	}
}

func (p *PrefixedCountNode) Clone() Node {
	return NewPrefixedCountNode(*p.Prefix.Clone().(*NumberTypeNode))
}

func (p *PrefixedCountNode) IsFixedSize() bool {
	return false
}

func (p *PrefixedCountNode) GetFixedSize() *int {
	return nil
}

func (p *PrefixedCountNode) Validate() error {
	if err := p.BaseNode.Validate(); err != nil {
		return err
	}

	if err := p.Prefix.Validate(); err != nil {
		return fmt.Errorf("invalid prefixed count prefix: %w", err)
	}

	return nil
}

func (p *PrefixedCountNode) Children() []Node {
	return []Node{&p.Prefix}
}

func (p *PrefixedCountNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(p.kind),
		"prefix": p.Prefix,
	}
	return json.Marshal(data)
}

// RemainderCountNode represents a count that uses the remainder of available space
type RemainderCountNode struct {
	BaseJSONNode
}

func NewRemainderCountNode() *RemainderCountNode {
	return &RemainderCountNode{
		BaseJSONNode: BaseJSONNode{BaseNode: BaseNode{kind: NodeKindRemainderCountNode}},
	}
}

func (r *RemainderCountNode) Clone() Node {
	return NewRemainderCountNode()
}

func (r *RemainderCountNode) IsFixedSize() bool {
	return false
}

func (r *RemainderCountNode) GetFixedSize() *int {
	return nil
}

func (r *RemainderCountNode) Validate() error {
	return r.BaseNode.Validate()
}

func (r *RemainderCountNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(r.kind),
	}
	return json.Marshal(data)
}
