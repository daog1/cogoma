package node_types

import (
	"encoding/json"
	"fmt"
)

// ErrorNode represents an error definition
type ErrorNode interface {
	Node
	GetName() string
	GetCode() int
	GetMessage() string
	GetDocs() *Docs
}

// ConcreteErrorNode is a concrete implementation of ErrorNode
type ConcreteErrorNode struct {
	BaseJSONNode
	Name    string `json:"name"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Docs    *Docs           `json:"docs,omitempty"`
}

func NewConcreteErrorNode(name string, code int, message string) *ConcreteErrorNode {
	return &ConcreteErrorNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindError},
		},
		Name:    name,
		Code:    code,
		Message: message,
	}
}

func (c *ConcreteErrorNode) GetName() string {
	return c.Name
}

func (c *ConcreteErrorNode) GetCode() int {
	return c.Code
}

func (c *ConcreteErrorNode) GetMessage() string {
	return c.Message
}

func (c *ConcreteErrorNode) GetDocs() *Docs {
	return c.Docs
}

func (c *ConcreteErrorNode) Clone() Node {
	clone := NewConcreteErrorNode(c.Name, c.Code, c.Message)
	clone.Docs = c.Docs
	return clone
}

func (c *ConcreteErrorNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Name == "" {
		return fmt.Errorf("error name cannot be empty")
	}

	if c.Code < 0 {
		return fmt.Errorf("error code must be non-negative: %d", c.Code)
	}

	if c.Message == "" {
		return fmt.Errorf("error message cannot be empty")
	}

	return nil
}

func (c *ConcreteErrorNode) WithDocs(docs Docs) *ConcreteErrorNode {
	c.Docs = &docs
	return c
}

func (c *ConcreteErrorNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(c.kind),
		"name":    c.Name,
		"code":    c.Code,
		"message": c.Message,
		"docs":    c.Docs,
	}
	return json.Marshal(data)
}
