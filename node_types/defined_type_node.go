package node_types

import (
	"encoding/json"
	"fmt"
)

// DefinedTypeNode represents a defined type
type DefinedTypeNode interface {
	Node
	GetName() string
	GetType() TypeNode
	GetDocs() *Docs
}

// ConcreteDefinedTypeNode is a concrete implementation of DefinedTypeNode
type ConcreteDefinedTypeNode struct {
	BaseJSONNode
	Name string   `json:"name"`
	Type TypeNode `json:"type"`
	Docs *Docs    `json:"docs,omitempty"`
}

func NewConcreteDefinedTypeNode(name string, definedType TypeNode) *ConcreteDefinedTypeNode {
	return &ConcreteDefinedTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindDefinedType},
		},
		Name: name,
		Type: definedType,
	}
}

func (c *ConcreteDefinedTypeNode) GetName() string {
	return c.Name
}

func (c *ConcreteDefinedTypeNode) GetType() TypeNode {
	return c.Type
}

func (c *ConcreteDefinedTypeNode) GetDocs() *Docs {
	return c.Docs
}

func (c *ConcreteDefinedTypeNode) Clone() Node {
	clone := NewConcreteDefinedTypeNode(c.Name, c.Type.Clone().(TypeNode))
	clone.Docs = c.Docs
	return clone
}

func (c *ConcreteDefinedTypeNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Name == "" {
		return fmt.Errorf("defined type name cannot be empty")
	}

	if c.Type == nil {
		return fmt.Errorf("defined type cannot be nil")
	}

	if err := c.Type.Validate(); err != nil {
		return fmt.Errorf("invalid defined type: %w", err)
	}

	return nil
}

func (c *ConcreteDefinedTypeNode) Children() []Node {
	return []Node{c.Type}
}

func (c *ConcreteDefinedTypeNode) WithDocs(docs Docs) *ConcreteDefinedTypeNode {
	c.Docs = &docs
	return c
}

func (c *ConcreteDefinedTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(c.kind),
		"name": c.Name,
		"type": c.Type,
		"docs": c.Docs,
	}
	return json.Marshal(data)
}
