package node_types

import (
	"encoding/json"
	"fmt"
)

// PdaNode represents a PDA (Program Derived Address) definition
type PdaNode interface {
	Node
	GetName() string
	GetSeeds() []PdaSeedNode
	GetDocs() *Docs
}

// ConcretePdaNode is a concrete implementation of PdaNode
type ConcretePdaNode struct {
	BaseJSONNode
	Name  string        `json:"name"`
	Seeds []PdaSeedNode `json:"seeds"`
	Docs  *Docs         `json:"docs,omitempty"`
}

func NewConcretePdaNode(name string) *ConcretePdaNode {
	return &ConcretePdaNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindPda},
		},
		Name:  name,
		Seeds: make([]PdaSeedNode, 0),
	}
}

func (c *ConcretePdaNode) GetName() string {
	return c.Name
}

func (c *ConcretePdaNode) GetSeeds() []PdaSeedNode {
	seeds := make([]PdaSeedNode, len(c.Seeds))
	for i, seed := range c.Seeds {
		seeds[i] = seed
	}
	return seeds
}

func (c *ConcretePdaNode) GetDocs() *Docs {
	return c.Docs
}

func (c *ConcretePdaNode) Clone() Node {
	clonedSeeds := make([]PdaSeedNode, len(c.Seeds))
	for i, seed := range c.Seeds {
		clonedSeeds[i] = seed.Clone().(PdaSeedNode)
	}
	clone := NewConcretePdaNode(c.Name)
	clone.Seeds = clonedSeeds
	clone.Docs = c.Docs
	return clone
}

func (c *ConcretePdaNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Name == "" {
		return fmt.Errorf("PDA name cannot be empty")
	}

	for i, seed := range c.Seeds {
		if any(seed) == nil {
			return fmt.Errorf("PDA seed at index %d cannot be nil", i)
		}
		if err := seed.Validate(); err != nil {
			return fmt.Errorf("invalid PDA seed at index %d: %w", i, err)
		}
	}

	return nil
}

func (c *ConcretePdaNode) Children() []Node {
	children := make([]Node, len(c.Seeds))
	for i, seed := range c.Seeds {
		children[i] = seed
	}
	return children
}

func (c *ConcretePdaNode) AddSeed(seed PdaSeedNode) *ConcretePdaNode {
	c.Seeds = append(c.Seeds, seed)
	return c
}

func (c *ConcretePdaNode) WithDocs(docs Docs) *ConcretePdaNode {
	c.Docs = &docs
	return c
}

func (c *ConcretePdaNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(c.kind),
		"name":  c.Name,
		"seeds": c.Seeds,
		"docs":  c.Docs,
	}
	return json.Marshal(data)
}
