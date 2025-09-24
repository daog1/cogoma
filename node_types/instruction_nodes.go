package node_types

import (
	"encoding/json"
	"fmt"
)

// InstructionAccountNode represents an instruction account
type InstructionAccountNode interface {
	Node
	GetName() string
	GetDocs() *Docs
	GetIsOptional() bool
	GetIsSigner() BoolModifier
	GetIsWritable() BoolModifier
	GetDefaultValue() ValueNode
}

// BoolModifier represents a boolean modifier
type BoolModifier string

const (
	BoolModifierTrue      BoolModifier = "true"
	BoolModifierFalse     BoolModifier = "false"
	BoolModifierInherited BoolModifier = "inherited"
)

// ConcreteInstructionAccountNode is a concrete implementation of InstructionAccountNode
type ConcreteInstructionAccountNode struct {
	BaseJSONNode
	Name         string       `json:"name"`
	Docs         *Docs        `json:"docs,omitempty"`
	IsOptional   bool         `json:"isOptional"`
	IsSigner     BoolModifier `json:"isSigner"`
	IsWritable   BoolModifier `json:"isWritable"`
	Pda          *LinkNode    `json:"pda,omitempty"`
	DefaultValue ValueNode    `json:"defaultValue,omitempty"`
}

func NewConcreteInstructionAccountNode(name string) *ConcreteInstructionAccountNode {
	return &ConcreteInstructionAccountNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindInstructionAccount},
		},
		Name:       name,
		IsSigner:   BoolModifierInherited,
		IsWritable: BoolModifierInherited,
	}
}

func (c *ConcreteInstructionAccountNode) GetName() string {
	return c.Name
}

func (c *ConcreteInstructionAccountNode) GetDocs() *Docs {
	return c.Docs
}

func (c *ConcreteInstructionAccountNode) GetIsOptional() bool {
	return c.IsOptional
}

func (c *ConcreteInstructionAccountNode) GetIsSigner() BoolModifier {
	return c.IsSigner
}

func (c *ConcreteInstructionAccountNode) GetIsWritable() BoolModifier {
	return c.IsWritable
}

func (c *ConcreteInstructionAccountNode) Clone() Node {
	clone := NewConcreteInstructionAccountNode(c.Name)
	clone.Docs = c.Docs
	clone.IsOptional = c.IsOptional
	clone.IsSigner = c.IsSigner
	clone.IsWritable = c.IsWritable
	if c.Pda != nil {
		pda := (*c.Pda).Clone().(LinkNode)
		clone.Pda = &pda
	}
	if c.DefaultValue != nil {
		clone.DefaultValue = c.DefaultValue.Clone().(ValueNode)
	}
	return clone
}

func (c *ConcreteInstructionAccountNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Name == "" {
		return fmt.Errorf("instruction account name cannot be empty")
	}

	// Validate boolean modifiers
	validModifiers := map[BoolModifier]bool{
		BoolModifierTrue:      true,
		BoolModifierFalse:     true,
		BoolModifierInherited: true,
	}

	if !validModifiers[c.IsSigner] {
		return fmt.Errorf("invalid isSigner modifier: %s", c.IsSigner)
	}

	if !validModifiers[c.IsWritable] {
		return fmt.Errorf("invalid isWritable modifier: %s", c.IsWritable)
	}

	if c.Pda != nil {
		if err := (*c.Pda).Validate(); err != nil {
			return fmt.Errorf("invalid PDA link: %w", err)
		}
	}

	if c.DefaultValue != nil {
		if err := c.DefaultValue.Validate(); err != nil {
			return fmt.Errorf("invalid default value: %w", err)
		}
	}

	return nil
}

func (c *ConcreteInstructionAccountNode) Children() []Node {
	children := []Node{}
	if c.Pda != nil {
		children = append(children, *c.Pda)
	}
	if c.DefaultValue != nil {
		children = append(children, c.DefaultValue)
	}
	return children
}

func (c *ConcreteInstructionAccountNode) WithDocs(docs Docs) *ConcreteInstructionAccountNode {
	c.Docs = &docs
	return c
}

func (c *ConcreteInstructionAccountNode) WithIsOptional(isOptional bool) *ConcreteInstructionAccountNode {
	c.IsOptional = isOptional
	return c
}

func (c *ConcreteInstructionAccountNode) WithIsSigner(isSigner BoolModifier) *ConcreteInstructionAccountNode {
	c.IsSigner = isSigner
	return c
}

func (c *ConcreteInstructionAccountNode) WithIsWritable(isWritable BoolModifier) *ConcreteInstructionAccountNode {
	c.IsWritable = isWritable
	return c
}

func (c *ConcreteInstructionAccountNode) WithDefaultValue(defaultValue ValueNode) *ConcreteInstructionAccountNode {
	c.DefaultValue = defaultValue
	return c
}

func (c *ConcreteInstructionAccountNode) GetDefaultValue() ValueNode {
	return c.DefaultValue
}

func (c *ConcreteInstructionAccountNode) WithPda(pda LinkNode) *ConcreteInstructionAccountNode {
	c.Pda = &pda
	return c
}

func (c *ConcreteInstructionAccountNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":         string(c.kind),
		"name":         c.Name,
		"docs":         c.Docs,
		"isOptional":   c.IsOptional,
		"isSigner":     c.IsSigner,
		"isWritable":   c.IsWritable,
		"pda":          c.Pda,
		"defaultValue": c.DefaultValue,
	}
	return json.Marshal(data)
}

// InstructionArgumentNode represents an instruction argument
type InstructionArgumentNode interface {
	Node
	GetName() string
	GetType() TypeNode
	GetDocs() *Docs
	GetDefaultValue() ValueNode
	GetDefaultValueStrategy() *DefaultValueStrategy
}

// ConcreteInstructionArgumentNode is a concrete implementation of InstructionArgumentNode
type ConcreteInstructionArgumentNode struct {
	BaseJSONNode
	Name                 string                `json:"name"`
	Type                 TypeNode              `json:"type"`
	Docs                 *Docs                 `json:"docs,omitempty"`
	DefaultValue         ValueNode             `json:"defaultValue,omitempty"`
	DefaultValueStrategy *DefaultValueStrategy `json:"defaultValueStrategy,omitempty"`
}

func NewConcreteInstructionArgumentNode(name string, argType TypeNode) *ConcreteInstructionArgumentNode {
	return &ConcreteInstructionArgumentNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindInstructionArgument},
		},
		Name: name,
		Type: argType,
	}
}

func (c *ConcreteInstructionArgumentNode) GetName() string {
	return c.Name
}

func (c *ConcreteInstructionArgumentNode) GetType() TypeNode {
	return c.Type
}
func (c *ConcreteInstructionArgumentNode) GetDefaultValue() ValueNode {
	return c.DefaultValue
}

func (c *ConcreteInstructionArgumentNode) GetDocs() *Docs {
	return c.Docs
}

func (c *ConcreteInstructionArgumentNode) Clone() Node {
	clone := NewConcreteInstructionArgumentNode(c.Name, c.Type.Clone().(TypeNode))
	clone.Docs = c.Docs
	if c.DefaultValue != nil {
		clone.DefaultValue = c.DefaultValue.Clone().(ValueNode)
	}
	if c.DefaultValueStrategy != nil {
		strategy := *c.DefaultValueStrategy
		clone.DefaultValueStrategy = &strategy
	}
	return clone
}

func (c *ConcreteInstructionArgumentNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Name == "" {
		return fmt.Errorf("instruction argument name cannot be empty")
	}

	if c.Type == nil {
		return fmt.Errorf("instruction argument type cannot be nil")
	}

	if err := c.Type.Validate(); err != nil {
		return fmt.Errorf("invalid instruction argument type: %w", err)
	}

	if c.DefaultValue != nil {
		if err := c.DefaultValue.Validate(); err != nil {
			return fmt.Errorf("invalid default value: %w", err)
		}
	}

	return nil
}

func (c *ConcreteInstructionArgumentNode) Children() []Node {
	children := []Node{c.Type}
	if c.DefaultValue != nil {
		children = append(children, c.DefaultValue)
	}
	return children
}

func (c *ConcreteInstructionArgumentNode) WithDocs(docs Docs) *ConcreteInstructionArgumentNode {
	c.Docs = &docs
	return c
}

func (c *ConcreteInstructionArgumentNode) WithDefaultValue(defaultValue ValueNode) *ConcreteInstructionArgumentNode {
	c.DefaultValue = defaultValue
	return c
}

func (c *ConcreteInstructionArgumentNode) WithDefaultValueStrategy(strategy DefaultValueStrategy) *ConcreteInstructionArgumentNode {
	c.DefaultValueStrategy = &strategy
	return c
}

func (c *ConcreteInstructionArgumentNode) GetDefaultValueStrategy() *DefaultValueStrategy {
	return c.DefaultValueStrategy
}

func (c *ConcreteInstructionArgumentNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":                 string(c.kind),
		"name":                 c.Name,
		"type":                 c.Type,
		"docs":                 c.Docs,
		"defaultValue":         c.DefaultValue,
		"defaultValueStrategy": c.DefaultValueStrategy,
	}
	return json.Marshal(data)
}

// InstructionRemainingAccountsNode represents instruction remaining accounts
type InstructionRemainingAccountsNode interface {
	Node
}

// ConcreteInstructionRemainingAccountsNode is a concrete implementation of InstructionRemainingAccountsNode
type ConcreteInstructionRemainingAccountsNode struct {
	BaseJSONNode
	IsOptional bool      `json:"isOptional"`
	IsWritable bool      `json:"isWritable"`
	Value      ValueNode `json:"value"`
}

func NewConcreteInstructionRemainingAccountsNode(value ValueNode) *ConcreteInstructionRemainingAccountsNode {
	return &ConcreteInstructionRemainingAccountsNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindInstructionRemainingAccounts},
		},
		Value: value,
	}
}

func (c *ConcreteInstructionRemainingAccountsNode) Clone() Node {
	return NewConcreteInstructionRemainingAccountsNode(c.Value.Clone().(ValueNode))
}

func (c *ConcreteInstructionRemainingAccountsNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Value == nil {
		return fmt.Errorf("instruction remaining accounts value cannot be nil")
	}

	if err := c.Value.Validate(); err != nil {
		return fmt.Errorf("invalid instruction remaining accounts value: %w", err)
	}

	return nil
}

func (c *ConcreteInstructionRemainingAccountsNode) Children() []Node {
	return []Node{c.Value}
}

func (c *ConcreteInstructionRemainingAccountsNode) WithIsOptional(isOptional bool) *ConcreteInstructionRemainingAccountsNode {
	c.IsOptional = isOptional
	return c
}

func (c *ConcreteInstructionRemainingAccountsNode) WithIsWritable(isWritable bool) *ConcreteInstructionRemainingAccountsNode {
	c.IsWritable = isWritable
	return c
}

func (c *ConcreteInstructionRemainingAccountsNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":       string(c.kind),
		"isOptional": c.IsOptional,
		"isWritable": c.IsWritable,
		"value":      c.Value,
	}
	return json.Marshal(data)
}

// InstructionByteDeltaNode represents instruction byte delta
type InstructionByteDeltaNode interface {
	Node
}

// ConcreteInstructionByteDeltaNode is a concrete implementation of InstructionByteDeltaNode
type ConcreteInstructionByteDeltaNode struct {
	BaseJSONNode
	Value      ValueNode `json:"value"`
	WithHeader *bool     `json:"withHeader,omitempty"`
}

func NewConcreteInstructionByteDeltaNode(value ValueNode) *ConcreteInstructionByteDeltaNode {
	return &ConcreteInstructionByteDeltaNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindInstructionByteDelta},
		},
		Value: value,
	}
}

func (c *ConcreteInstructionByteDeltaNode) Clone() Node {
	clone := NewConcreteInstructionByteDeltaNode(c.Value.Clone().(ValueNode))
	clone.WithHeader = c.WithHeader
	return clone
}

func (c *ConcreteInstructionByteDeltaNode) Validate() error {
	if err := c.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if c.Value == nil {
		return fmt.Errorf("instruction byte delta value cannot be nil")
	}

	if err := c.Value.Validate(); err != nil {
		return fmt.Errorf("invalid instruction byte delta value: %w", err)
	}

	return nil
}

func (c *ConcreteInstructionByteDeltaNode) Children() []Node {
	return []Node{c.Value}
}

func (c *ConcreteInstructionByteDeltaNode) SetWithHeader(withHeader bool) *ConcreteInstructionByteDeltaNode {
	c.WithHeader = &withHeader
	return c
}

func (c *ConcreteInstructionByteDeltaNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":       string(c.kind),
		"value":      c.Value,
		"withHeader": c.WithHeader,
	}
	return json.Marshal(data)
}
