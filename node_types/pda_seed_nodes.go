package node_types

import (
	"encoding/json"
	"fmt"
)

// PdaSeedNode represents a PDA seed node
type PdaSeedNode interface {
	Node
}

// ConstantPdaSeedNode represents a constant PDA seed
type ConstantPdaSeedNode struct {
	BaseJSONNode
	Type  TypeNode `json:"type"`
	Value Node     `json:"value"` // Can be ValueNode or ProgramIdValueNode
}

func NewConstantPdaSeedNode(seedType TypeNode, value Node) *ConstantPdaSeedNode {
	return &ConstantPdaSeedNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: "constantPdaSeedNode"},
		},
		Type:  seedType,
		Value: value,
	}
}

func (c *ConstantPdaSeedNode) Clone() Node {
	return NewConstantPdaSeedNode(c.Type.Clone().(TypeNode), c.Value.Clone())
}

func (c *ConstantPdaSeedNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Type == nil {
		return fmt.Errorf("constant PDA seed type cannot be nil")
	}

	if c.Value == nil {
		return fmt.Errorf("constant PDA seed value cannot be nil")
	}

	if err := c.Type.Validate(); err != nil {
		return fmt.Errorf("invalid constant PDA seed type: %w", err)
	}

	if err := c.Value.Validate(); err != nil {
		return fmt.Errorf("invalid constant PDA seed value: %w", err)
	}

	return nil
}

func (c *ConstantPdaSeedNode) Children() []Node {
	return []Node{c.Type, c.Value}
}

func (c *ConstantPdaSeedNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(c.kind),
		"type":  c.Type,
		"value": c.Value,
	}
	return json.Marshal(data)
}

// NewConstantPdaSeedNodeFromProgramId creates a constant PDA seed node from a program ID
func NewConstantPdaSeedNodeFromProgramId() *ConstantPdaSeedNode {
	return NewConstantPdaSeedNode(NewPublicKeyTypeNode(), NewProgramIdValueNode())
}

// NewConstantPdaSeedNodeFromString creates a constant PDA seed node from a string
func NewConstantPdaSeedNodeFromString(encoding BytesEncoding, str string) *ConstantPdaSeedNode {
	stringType := NewStringTypeNode(encoding)
	return NewConstantPdaSeedNode(stringType, NewStringValueNode(str, stringType))
}

// NewConstantPdaSeedNodeFromBytes creates a constant PDA seed node from bytes
func NewConstantPdaSeedNodeFromBytes(encoding BytesEncoding, data string) *ConstantPdaSeedNode {
	bytesType := NewBytesTypeNode()
	return NewConstantPdaSeedNode(bytesType, NewBytesValueNodeFromBytes([]byte(data), bytesType))
}

// VariablePdaSeedNode represents a variable PDA seed
type VariablePdaSeedNode struct {
	BaseJSONNode
	Name string   `json:"name"`
	Docs *Docs    `json:"docs,omitempty"`
	Type TypeNode `json:"type"`
}

func NewVariablePdaSeedNode(name string, seedType TypeNode) *VariablePdaSeedNode {
	return &VariablePdaSeedNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindVariablePdaSeedNode},
		},
		Name: name,
		Type: seedType,
	}
}

// NewVariablePdaSeedNodeWithDocs creates a new VariablePdaSeedNode with documentation
func NewVariablePdaSeedNodeWithDocs(name string, seedType TypeNode, docs interface{}) *VariablePdaSeedNode {
	node := NewVariablePdaSeedNode(name, seedType)
	if docs != nil {
		parsedDocs := ParseDocs(docs)
		node.Docs = &parsedDocs
	}
	return node
}

func (v *VariablePdaSeedNode) Clone() Node {
	clone := &VariablePdaSeedNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: "variablePdaSeedNode"},
		},
		Name: v.Name,
		Type: v.Type.Clone().(TypeNode),
	}

	if v.Docs != nil {
		clone.Docs = &Docs{
			Description:        v.Docs.Description,
			Tags:               append([]string{}, v.Docs.Tags...),
			Examples:           append([]string{}, v.Docs.Examples...),
			Deprecated:         v.Docs.Deprecated,
			DeprecationMessage: v.Docs.DeprecationMessage,
			Since:              v.Docs.Since,
		}
	}

	return clone
}

func (v *VariablePdaSeedNode) Validate() error {
	if err := v.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if v.Name == "" {
		return fmt.Errorf("variable PDA seed name cannot be empty")
	}

	if any(v.Type) == nil {
		return fmt.Errorf("variable PDA seed type cannot be nil")
	}

	if err := v.Type.Validate(); err != nil {
		return fmt.Errorf("invalid variable PDA seed type: %w", err)
	}

	return nil
}

func (v *VariablePdaSeedNode) Children() []Node {
	return []Node{v.Type}
}

func (v *VariablePdaSeedNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(v.kind),
		"name": v.Name,
		"type": v.Type,
	}

	if v.Docs != nil {
		// Convert Docs to string array format to match TypeScript implementation
		if v.Docs.Description != "" {
			data["docs"] = []string{v.Docs.Description}
		}
	}

	return json.Marshal(data)
}
