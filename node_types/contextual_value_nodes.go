package node_types

import (
	"encoding/json"
	"fmt"
)

// ContextualValueNode represents a contextual value node
type ContextualValueNode interface {
	Node
}

// AccountValueNode represents an account value
type AccountValueNode struct {
	BaseJSONNode
	Name string `json:"name"`
}

func NewAccountValueNode(name string) *AccountValueNode {
	// Convert to camelCase
	camelName := ToCamelCase(name)

	return &AccountValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindAccountValue},
		},
		Name: camelName,
	}
}

func (a *AccountValueNode) Clone() Node {
	return NewAccountValueNode(a.Name)
}

func (a *AccountValueNode) Validate() error {
	if err := a.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if a.Name == "" {
		return fmt.Errorf("account value name cannot be empty")
	}

	return nil
}

// GetName returns the name of the account value
func (a *AccountValueNode) GetName() string {
	return a.Name
}

func (a *AccountValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(a.kind),
		"name": a.Name,
	}
	return json.Marshal(data)
}
func (a *AccountValueNode) GetValue() interface{} {
	return nil
}
func (a *AccountValueNode) GetValueType() TypeNode {
	return nil
}

// ArgumentValueNode represents an argument value
type ArgumentValueNode struct {
	BaseValueNode
	Name string `json:"name"`
}

func NewArgumentValueNode(name string) *ArgumentValueNode {
	// Convert to camelCase
	camelName := ToCamelCase(name)

	return &ArgumentValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindArgumentValue},
			},
		},
		Name: camelName,
	}
}

func (a *ArgumentValueNode) GetValue() interface{} {
	// ArgumentValueNode doesn't have a concrete value, it's contextual
	return nil
}

func (a *ArgumentValueNode) Clone() Node {
	return NewArgumentValueNode(a.Name)
}

func (a *ArgumentValueNode) Validate() error {
	if err := a.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if a.Name == "" {
		return fmt.Errorf("argument value name cannot be empty")
	}

	return nil
}

// GetName returns the name of the argument value
func (a *ArgumentValueNode) GetName() string {
	return a.Name
}

func (a *ArgumentValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(a.kind),
		"name": a.Name,
	}
	return json.Marshal(data)
}

// PayerValueNode represents a payer value
type PayerValueNode struct {
	BaseValueNode
}

func NewPayerValueNode() *PayerValueNode {
	// Create a dummy type for the payer value
	// In practice, this would be a specific type like PublicKeyType
	publicKeyType := NewPublicKeyTypeNode()

	return &PayerValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPayerValue},
			},
			valueType: publicKeyType,
		},
	}
}

func (p *PayerValueNode) GetValue() interface{} {
	// PayerValueNode doesn't have a concrete value, it's contextual
	return nil
}

func (p *PayerValueNode) Clone() Node {
	return NewPayerValueNode()
}

func (p *PayerValueNode) Validate() error {
	return p.BaseValueNode.Validate()
}

func (p *PayerValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(p.kind),
	}
	return json.Marshal(data)
}

// IdentityValueNode represents an identity value
type IdentityValueNode struct {
	BaseValueNode
}

func NewIdentityValueNode() *IdentityValueNode {
	return &IdentityValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindIdentityValue},
			},
		},
	}
}

func (i *IdentityValueNode) GetValue() interface{} {
	// IdentityValueNode doesn't have a concrete value, it's contextual
	return nil
}

func (i *IdentityValueNode) Clone() Node {
	return NewIdentityValueNode()
}

func (i *IdentityValueNode) Validate() error {
	return i.BaseJSONNode.Validate()
}

func (i *IdentityValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(i.kind),
	}
	return json.Marshal(data)
}

// ProgramIdValueNode represents a program ID value
type ProgramIdValueNode struct {
	BaseJSONNode
}

func NewProgramIdValueNode() *ProgramIdValueNode {
	return &ProgramIdValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindProgramIdValue},
		},
	}
}

func (p *ProgramIdValueNode) Clone() Node {
	return NewProgramIdValueNode()
}

func (p *ProgramIdValueNode) Validate() error {
	return p.BaseJSONNode.Validate()
}

func (p *ProgramIdValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(p.kind),
	}
	return json.Marshal(data)
}

// PdaValueNode represents a PDA value
type PdaValueNode struct {
	BaseJSONNode
	Pda   LinkNode            `json:"pda"`
	Seeds []*PdaSeedValueNode `json:"seeds"`
}

func NewPdaValueNode(pda LinkNode, seeds ...*PdaSeedValueNode) *PdaValueNode {
	return &PdaValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindPdaValue},
		},
		Pda:   pda,
		Seeds: seeds,
	}
}

func (p *PdaValueNode) Clone() Node {
	clonedSeeds := make([]*PdaSeedValueNode, len(p.Seeds))
	for i, seed := range p.Seeds {
		clonedSeeds[i] = seed.Clone().(*PdaSeedValueNode)
	}

	var clonedPda LinkNode
	if p.Pda != nil {
		clonedPda = p.Pda.Clone().(LinkNode)
	}

	return NewPdaValueNode(clonedPda, clonedSeeds...)
}
func (p *PdaValueNode) GetValue() interface{} {
	return nil
}
func (p *PdaValueNode) GetValueType() TypeNode {
	return nil
}

func (p *PdaValueNode) Validate() error {
	if err := p.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if p.Pda == nil {
		return fmt.Errorf("PDA value PDA cannot be nil")
	}

	if err := p.Pda.Validate(); err != nil {
		return fmt.Errorf("invalid PDA value PDA: %w", err)
	}

	for i, seed := range p.Seeds {
		if err := seed.Validate(); err != nil {
			return fmt.Errorf("invalid PDA seed at index %d: %w", i, err)
		}
	}

	return nil
}

func (p *PdaValueNode) Children() []Node {
	children := make([]Node, 0, len(p.Seeds)+1)
	if p.Pda != nil {
		children = append(children, p.Pda)
	}
	for _, seed := range p.Seeds {
		if seed != nil {
			children = append(children, seed)
		}
	}
	return children
}

func (p *PdaValueNode) GetPda() LinkNode {
	return p.Pda
}

func (p *PdaValueNode) GetSeeds() []*PdaSeedValueNode {
	return p.Seeds
}

func (p *PdaValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(p.kind),
		"pda":   p.Pda,
		"seeds": p.Seeds,
	}
	return json.Marshal(data)
}

// PdaSeedValueNode represents a PDA seed value
type PdaSeedValueNode struct {
	BaseJSONNode
	Name  string    `json:"name"`
	Value ValueNode `json:"value"`
}

func NewPdaSeedValueNode(name string, value ValueNode) *PdaSeedValueNode {
	// Convert to camelCase
	camelName := ToCamelCase(name)

	return &PdaSeedValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindPdaSeedValue},
		},
		Name:  camelName,
		Value: value,
	}
}

func (p *PdaSeedValueNode) Clone() Node {
	var clonedValue ValueNode
	if p.Value != nil {
		clonedValue = p.Value.Clone().(ValueNode)
	}
	return NewPdaSeedValueNode(p.Name, clonedValue)
}

func (p *PdaSeedValueNode) Validate() error {
	if err := p.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if p.Name == "" {
		return fmt.Errorf("PDA seed value name cannot be empty")
	}

	if p.Value == nil {
		return fmt.Errorf("PDA seed value cannot be nil")
	}

	if err := p.Value.Validate(); err != nil {
		return fmt.Errorf("invalid PDA seed value: %w", err)
	}

	return nil
}

func (p *PdaSeedValueNode) Children() []Node {
	return []Node{p.Value}
}

func (p *PdaSeedValueNode) GetName() string {
	return p.Name
}

func (p *PdaSeedValueNode) GetValue() ValueNode {
	return p.Value
}

func (p *PdaSeedValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(p.kind),
		"name":  p.Name,
		"value": p.Value,
	}
	return json.Marshal(data)
}
