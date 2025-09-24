package node_types

import (
	"encoding/json"
	"fmt"
)

// EnumVariantTypeNode represents the base interface for enum variant types
type EnumVariantTypeNode interface {
	Node
	IsEnumVariantTypeNode() bool
	GetName() string
	GetDiscriminator() *int
	GetDocs() *Docs
}

// EnumEmptyVariantTypeNode represents an empty enum variant type
type EnumEmptyVariantTypeNode struct {
	BaseJSONNode
	Name          string `json:"name"`
	Discriminator *int   `json:"discriminator,omitempty"`
	Docs          *Docs  `json:"docs,omitempty"`
}

func NewEnumEmptyVariantTypeNode(name string) *EnumEmptyVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)

	return &EnumEmptyVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumEmptyVariantType},
		},
		Name: camelCaseName,
	}
}

func NewEnumEmptyVariantTypeNodeWithDiscriminator(name string, discriminator int) *EnumEmptyVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)

	return &EnumEmptyVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumEmptyVariantType},
		},
		Name:          camelCaseName,
		Discriminator: &discriminator,
	}
}

func (e *EnumEmptyVariantTypeNode) GetName() string {
	return e.Name
}

func (e *EnumEmptyVariantTypeNode) GetDiscriminator() *int {
	return e.Discriminator
}

func (e *EnumEmptyVariantTypeNode) GetDocs() *Docs {
	return e.Docs
}

// IsEnumVariantTypeNode always returns true for enum variant type nodes
func (e *EnumEmptyVariantTypeNode) IsEnumVariantTypeNode() bool {
	return true
}

func (e *EnumEmptyVariantTypeNode) Clone() Node {
	clone := NewEnumEmptyVariantTypeNode(e.Name)
	clone.Discriminator = e.Discriminator
	clone.Docs = e.Docs
	return clone
}
func (e *EnumEmptyVariantTypeNode) Validate() error {
	if err := e.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if e.Name == "" {
		return fmt.Errorf("enum variant type name cannot be empty")
	}

	return nil
}

func (e *EnumEmptyVariantTypeNode) WithDocs(docs Docs) *EnumEmptyVariantTypeNode {
	e.Docs = &docs
	return e
}

func (e *EnumEmptyVariantTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":          string(e.kind),
		"name":          e.Name,
		"discriminator": e.Discriminator,
		"docs":          e.Docs,
	}
	return json.Marshal(data)
}

// EnumStructVariantTypeNode represents a struct enum variant type
type EnumStructVariantTypeNode struct {
	BaseJSONNode
	Name          string         `json:"name"`
	Discriminator *int           `json:"discriminator,omitempty"`
	Docs          *Docs          `json:"docs,omitempty"`
	Struct        NestedTypeNode `json:"struct"`
}

func NewEnumStructVariantTypeNode(name string, structNode NestedTypeNode) *EnumStructVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)
	
	return &EnumStructVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumStructVariantType},
		},
		Name:   camelCaseName,
		Struct: structNode,
	}
}

func NewEnumStructVariantTypeNodeWithDiscriminator(name string, structNode NestedTypeNode, discriminator int) *EnumStructVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)
	
	return &EnumStructVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumStructVariantType},
		},
		Name:          camelCaseName,
		Struct:        structNode,
		Discriminator: &discriminator,
	}
}

func (e *EnumStructVariantTypeNode) GetName() string {
	return e.Name
}

func (e *EnumStructVariantTypeNode) GetDiscriminator() *int {
	return e.Discriminator
}

func (e *EnumStructVariantTypeNode) GetDocs() *Docs {
	return e.Docs
}

// IsEnumVariantTypeNode always returns true for enum variant type nodes
func (e *EnumStructVariantTypeNode) IsEnumVariantTypeNode() bool {
	return true
}

func (e *EnumStructVariantTypeNode) Clone() Node {
	clone := NewEnumStructVariantTypeNode(e.Name, e.Struct.Clone().(NestedTypeNode))
	clone.Discriminator = e.Discriminator
	clone.Docs = e.Docs
	return clone
}

func (e *EnumStructVariantTypeNode) Validate() error {
	if err := e.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if e.Name == "" {
		return fmt.Errorf("enum variant type name cannot be empty")
	}

	if e.Struct == nil {
		return fmt.Errorf("enum struct variant type must have a struct")
	}

	if err := e.Struct.Validate(); err != nil {
		return fmt.Errorf("invalid struct in enum struct variant type: %w", err)
	}

	return nil
}

func (e *EnumStructVariantTypeNode) Children() []Node {
	return []Node{e.Struct}
}

func (e *EnumStructVariantTypeNode) WithDocs(docs Docs) *EnumStructVariantTypeNode {
	e.Docs = &docs
	return e
}

func (e *EnumStructVariantTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":          string(e.kind),
		"name":          e.Name,
		"discriminator": e.Discriminator,
		"docs":          e.Docs,
		"struct":        e.Struct,
	}
	return json.Marshal(data)
}
// EnumTupleVariantTypeNode represents a tuple enum variant type
type EnumTupleVariantTypeNode struct {
	BaseJSONNode
	Name          string         `json:"name"`
	Discriminator *int           `json:"discriminator,omitempty"`
	Docs          *Docs          `json:"docs,omitempty"`
	Tuple         NestedTypeNode `json:"tuple"`
}

func NewEnumTupleVariantTypeNode(name string, tupleNode NestedTypeNode) *EnumTupleVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)

	return &EnumTupleVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumTupleVariantType},
		},
		Name:  camelCaseName,
		Tuple: tupleNode,
	}
}

func NewEnumTupleVariantTypeNodeWithDiscriminator(name string, tupleNode NestedTypeNode, discriminator int) *EnumTupleVariantTypeNode {
	// Convert name to camelCase
	camelCaseName := ToCamelCase(name)

	return &EnumTupleVariantTypeNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindEnumTupleVariantType},
		},
		Name:          camelCaseName,
		Tuple:         tupleNode,
		Discriminator: &discriminator,
	}
}

func (e *EnumTupleVariantTypeNode) GetName() string {
	return e.Name
}

func (e *EnumTupleVariantTypeNode) GetDiscriminator() *int {
	return e.Discriminator
}

func (e *EnumTupleVariantTypeNode) GetDocs() *Docs {
	return e.Docs
}

// IsEnumVariantTypeNode always returns true for enum variant type nodes
func (e *EnumTupleVariantTypeNode) IsEnumVariantTypeNode() bool {
	return true
}

func (e *EnumTupleVariantTypeNode) Clone() Node {
	clone := NewEnumTupleVariantTypeNode(e.Name, e.Tuple.Clone().(NestedTypeNode))
	clone.Discriminator = e.Discriminator
	clone.Docs = e.Docs
	return clone
}

func (e *EnumTupleVariantTypeNode) Validate() error {
	if err := e.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if e.Name == "" {
		return fmt.Errorf("enum variant type name cannot be empty")
	}

	if e.Tuple == nil {
		return fmt.Errorf("enum tuple variant type must have a tuple")
	}

	if err := e.Tuple.Validate(); err != nil {
		return fmt.Errorf("invalid tuple in enum tuple variant type: %w", err)
	}

	return nil
}

func (e *EnumTupleVariantTypeNode) Children() []Node {
	return []Node{e.Tuple}
}

func (e *EnumTupleVariantTypeNode) WithDocs(docs Docs) *EnumTupleVariantTypeNode {
	e.Docs = &docs
	return e
}

func (e *EnumTupleVariantTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":          string(e.kind),
		"name":          e.Name,
		"discriminator": e.Discriminator,
		"docs":          e.Docs,
		"tuple":         e.Tuple,
	}
	return json.Marshal(data)
}
