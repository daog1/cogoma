package node_types

import (
	"encoding/json"
	"fmt"
)

// DiscriminatorNode represents a discriminator node
type DiscriminatorNode interface {
	Node
	//GetName() string
}

// BaseDiscriminatorNode provides common functionality for discriminator nodes
type BaseDiscriminatorNode struct {
	BaseJSONNode
	Name string `json:"name"`
}

func (b *BaseDiscriminatorNode) GetName() string {
	return b.Name
}

func (b *BaseDiscriminatorNode) Validate() error {
	if err := b.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if b.Name == "" {
		return fmt.Errorf("discriminator name cannot be empty")
	}

	return nil
}

// ConstantDiscriminatorNode represents a constant discriminator
type ConstantDiscriminatorNode struct {
	BaseJSONNode
	Offset   int               `json:"offset"`
	Constant ConstantValueNode `json:"constant"`
}

func NewConstantDiscriminatorNode(constant ConstantValueNode, offset int) *ConstantDiscriminatorNode {
	return &ConstantDiscriminatorNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindConstantDiscriminator},
		},
		Offset:   offset,
		Constant: constant,
	}
}

func (c *ConstantDiscriminatorNode) Clone() Node {
	return NewConstantDiscriminatorNode(*c.Constant.Clone().(*ConstantValueNode), c.Offset)
}

func (c *ConstantDiscriminatorNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if err := c.Constant.Validate(); err != nil {
		return fmt.Errorf("invalid constant discriminator value: %w", err)
	}

	return nil
}

func (c *ConstantDiscriminatorNode) Children() []Node {
	return []Node{&c.Constant}
}

func (c *ConstantDiscriminatorNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(c.kind),
		"offset":   c.Offset,
		"constant": c.Constant,
	}
	return json.Marshal(data)
}

// FieldDiscriminatorNode represents a field discriminator
type FieldDiscriminatorNode struct {
	BaseJSONNode
	Name   string `json:"name"`
	Offset int    `json:"offset"`
}

func NewFieldDiscriminatorNode(name string, offset int) *FieldDiscriminatorNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)

	return &FieldDiscriminatorNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindFieldDiscriminator},
		},
		Name:   camelCaseName,
		Offset: offset,
	}
}

// NewFieldDiscriminatorNodeWithDefaultOffset creates a new field discriminator node with default offset 0
func NewFieldDiscriminatorNodeWithDefaultOffset(name string) *FieldDiscriminatorNode {
	return NewFieldDiscriminatorNode(name, 0)
}

func (f *FieldDiscriminatorNode) Clone() Node {
	return NewFieldDiscriminatorNode(f.Name, f.Offset)
}

func (f *FieldDiscriminatorNode) Validate() error {
	if err := f.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if f.Name == "" {
		return fmt.Errorf("field discriminator name cannot be empty")
	}

	return nil
}

func (f *FieldDiscriminatorNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(f.kind),
		"name":   f.Name,
		"offset": f.Offset,
	}
	return json.Marshal(data)
}

func (f *FieldDiscriminatorNode) GetName() string {
	return f.Name
}

// SizeDiscriminatorNode represents a size discriminator
type SizeDiscriminatorNode struct {
	BaseDiscriminatorNode
	Size uint `json:"size"`
}

func NewSizeDiscriminatorNode(name string, size uint) *SizeDiscriminatorNode {
	return &SizeDiscriminatorNode{
		BaseDiscriminatorNode: BaseDiscriminatorNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSizeDiscriminator},
			},
			Name: name,
		},
		Size: size,
	}
}

func (s *SizeDiscriminatorNode) Clone() Node {
	return NewSizeDiscriminatorNode(s.Name, s.Size)
}

func (s *SizeDiscriminatorNode) Validate() error {
	if err := s.BaseDiscriminatorNode.Validate(); err != nil {
		return err
	}

	/*if err := s.Size.Validate(); err != nil {
		return fmt.Errorf("invalid size discriminator: %w", err)
	}*/

	return nil
}

func (s *SizeDiscriminatorNode) Children() []Node {
	return []Node{}
}

func (s *SizeDiscriminatorNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(s.kind),
		"name": s.Name,
		"size": s.Size,
	}
	return json.Marshal(data)
}
