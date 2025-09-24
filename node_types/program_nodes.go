package node_types

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/bytedance/sonic"
	"github.com/bytedance/sonic/ast"
)

// RootNode represents the root of a Codama IDL tree
type RootNode struct {
	BaseJSONNode
	Standard           string        `json:"standard"`
	Version            CodamaVersion `json:"version"`
	Program            ProgramNode   `json:"program"`
	AdditionalPrograms []ProgramNode `json:"additionalPrograms,omitempty"`
}

func NewRootNode(program ProgramNode, additionalPrograms ...ProgramNode) *RootNode {
	return &RootNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindRoot},
		},
		Standard:           "codama",
		Version:            CodamaVersionV1,
		Program:            program,
		AdditionalPrograms: additionalPrograms,
	}
}

func (r *RootNode) String() string {
	return fmt.Sprintf("RootNode{standard: %s, version: %s, program: %s}", r.Standard, r.Version, r.Program)
}

func (r *RootNode) Clone() Node {
	clonedAdditional := make([]ProgramNode, len(r.AdditionalPrograms))
	for i, prog := range r.AdditionalPrograms {
		clonedAdditional[i] = prog.Clone().(ProgramNode)
	}
	return NewRootNode(r.Program.Clone().(ProgramNode), clonedAdditional...)
}

func (r *RootNode) Validate() error {
	if err := r.BaseJSONNode.Validate(); err != nil {
		return err
	}

	//if r.Standard != "codama" {
	//	return fmt.Errorf("invalid standard: %s", r.Standard)
	//}

	if r.Version == "" {
		return fmt.Errorf("version cannot be empty")
	}

	if r.Program == nil {
		return fmt.Errorf("program cannot be nil")
	}

	if err := r.Program.Validate(); err != nil {
		return fmt.Errorf("invalid program: %w", err)
	}

	for i, prog := range r.AdditionalPrograms {
		if prog == nil {
			return fmt.Errorf("additional program at index %d cannot be nil", i)
		}
		if err := prog.Validate(); err != nil {
			return fmt.Errorf("invalid additional program at index %d: %w", i, err)
		}
	}

	return nil
}

func (r *RootNode) Children() []Node {
	children := make([]Node, 1+len(r.AdditionalPrograms))
	children[0] = r.Program
	for i, prog := range r.AdditionalPrograms {
		children[i+1] = prog
	}
	return children
}

func (r *RootNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(r.kind),
		"standard": r.Standard,
		"version":  string(r.Version),
		"program":  r.Program,
	}
	if len(r.AdditionalPrograms) > 0 {
		data["additionalPrograms"] = r.AdditionalPrograms
	}
	return json.Marshal(data)
}

// ParseIDLSpec parses an IDL JSON file using Sonic AST and returns a RootNode
func ParseIDLSpec(filePath string) (*RootNode, error) {
	// Read the file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	// Parse the JSON content using Sonic AST
	var jsonRoot ast.Node
	if err := sonic.Unmarshal(data, &jsonRoot); err != nil {
		return nil, fmt.Errorf("failed to parse JSON with Sonic: %w", err)
	}

	rootNode, err := FromJSONRoot(&jsonRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to convert root node: %w", err)
	}

	return rootNode, nil
}

// UnmarshalJSON implements custom JSON unmarshaling for RootNode
// This is kept for backward compatibility
func (r *RootNode) UnmarshalJSON(data []byte) error {
	return r.FromJSON(data)
}

// ProgramNode represents a Solana program
type ProgramNode interface {
	Node
	GetName() string
	GetPublicKey() string
	GetVersion() ProgramVersion
	GetOrigin() *Origin
	GetDocs() *Docs
	GetAccounts() []AccountNode
	GetInstructions() []InstructionNode
	GetDefinedTypes() []DefinedTypeNode
	GetPdas() []PdaNode
	GetErrors() []ErrorNode
}

// ConcreteProgramNode is a concrete implementation of ProgramNode
type ConcreteProgramNode struct {
	BaseJSONNode
	Name         string            `json:"name"`
	PublicKey    string            `json:"publicKey"`
	Version      ProgramVersion    `json:"version"`
	Origin       *Origin           `json:"origin,omitempty"`
	Docs         *Docs             `json:"docs,omitempty"`
	Accounts     []AccountNode     `json:"accounts"`
	Instructions []InstructionNode `json:"instructions"`
	DefinedTypes []DefinedTypeNode `json:"definedTypes"`
	Errors       []ErrorNode       `json:"errors"`
	Pdas         []PdaNode         `json:"pdas"`
}

func NewConcreteProgramNode(
	name string,
	publicKey string,
	version ProgramVersion,
) *ConcreteProgramNode {
	return &ConcreteProgramNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindProgram},
		},
		Name:         name,
		PublicKey:    publicKey,
		Version:      version,
		Accounts:     make([]AccountNode, 0),
		Instructions: make([]InstructionNode, 0),
		DefinedTypes: make([]DefinedTypeNode, 0),
		Errors:       make([]ErrorNode, 0),
		Pdas:         make([]PdaNode, 0),
	}
}

func (p *ConcreteProgramNode) GetName() string {
	return p.Name
}

func (p *ConcreteProgramNode) GetPublicKey() string {
	return p.PublicKey
}

func (p *ConcreteProgramNode) GetVersion() ProgramVersion {
	return p.Version
}

func (p *ConcreteProgramNode) GetOrigin() *Origin {
	return p.Origin
}

func (p *ConcreteProgramNode) GetDocs() *Docs {
	return p.Docs
}

func (p *ConcreteProgramNode) GetAccounts() []AccountNode {
	return p.Accounts
}

func (p *ConcreteProgramNode) GetInstructions() []InstructionNode {
	return p.Instructions
}

func (p *ConcreteProgramNode) GetDefinedTypes() []DefinedTypeNode {
	return p.DefinedTypes
}

func (p *ConcreteProgramNode) GetPdas() []PdaNode {
	return p.Pdas
}

func (p *ConcreteProgramNode) GetErrors() []ErrorNode {
	return p.Errors
}

func (p *ConcreteProgramNode) Clone() Node {
	cloned := NewConcreteProgramNode(
		p.Name, p.PublicKey, p.Version,
	)
	cloned.Origin = p.Origin
	cloned.Docs = p.Docs

	for _, account := range p.Accounts {
		cloned.Accounts = append(cloned.Accounts, account.Clone().(AccountNode))
	}
	for _, instruction := range p.Instructions {
		cloned.Instructions = append(cloned.Instructions, instruction.Clone().(InstructionNode))
	}
	for _, definedType := range p.DefinedTypes {
		cloned.DefinedTypes = append(cloned.DefinedTypes, definedType.Clone().(DefinedTypeNode))
	}
	for _, err := range p.Errors {
		cloned.Errors = append(cloned.Errors, err.Clone().(ErrorNode))
	}
	for _, pda := range p.Pdas {
		cloned.Pdas = append(cloned.Pdas, pda.Clone().(PdaNode))
	}

	return cloned
}

func (p *ConcreteProgramNode) Validate() error {
	if err := p.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if p.Name == "" {
		return fmt.Errorf("program name cannot be empty")
	}

	//if p.PublicKey == "" {
	//	return fmt.Errorf("program public key cannot be empty")
	//}

	if p.Version == "" {
		return fmt.Errorf("program version cannot be empty")
	}

	// Validate all child nodes
	for i, account := range p.Accounts {
		if account == nil {
			return fmt.Errorf("account at index %d cannot be nil", i)
		}
		if err := account.Validate(); err != nil {
			return fmt.Errorf("invalid account at index %d: %w", i, err)
		}
	}

	for i, instruction := range p.Instructions {
		if instruction == nil {
			return fmt.Errorf("instruction at index %d cannot be nil", i)
		}
		if err := instruction.Validate(); err != nil {
			return fmt.Errorf("invalid instruction at index %d: %w", i, err)
		}
	}

	for i, definedType := range p.DefinedTypes {
		if definedType == nil {
			return fmt.Errorf("defined type at index %d cannot be nil", i)
		}
		if err := definedType.Validate(); err != nil {
			return fmt.Errorf("invalid defined type at index %d: %w", i, err)
		}
	}

	for i, errNode := range p.Errors {
		if errNode == nil {
			return fmt.Errorf("error at index %d cannot be nil", i)
		}
		if err := errNode.Validate(); err != nil {
			return fmt.Errorf("invalid error at index %d: %w", i, err)
		}
	}

	for i, pda := range p.Pdas {
		if pda == nil {
			return fmt.Errorf("pda at index %d cannot be nil", i)
		}
		if err := pda.Validate(); err != nil {
			return fmt.Errorf("invalid pda at index %d: %w", i, err)
		}
	}

	return nil
}

func (p *ConcreteProgramNode) Children() []Node {
	children := make([]Node, 0)
	for _, account := range p.Accounts {
		children = append(children, account)
	}
	for _, instruction := range p.Instructions {
		children = append(children, instruction)
	}
	for _, definedType := range p.DefinedTypes {
		children = append(children, definedType)
	}
	for _, errNode := range p.Errors {
		children = append(children, errNode)
	}
	for _, pda := range p.Pdas {
		children = append(children, pda)
	}
	return children
}

// Builder methods
func (p *ConcreteProgramNode) WithOrigin(origin Origin) *ConcreteProgramNode {
	p.Origin = &origin
	return p
}

func (p *ConcreteProgramNode) WithDocs(docs Docs) *ConcreteProgramNode {
	p.Docs = &docs
	return p
}

func (p *ConcreteProgramNode) AddAccount(account AccountNode) *ConcreteProgramNode {
	p.Accounts = append(p.Accounts, account)
	return p
}

func (p *ConcreteProgramNode) AddInstruction(instruction InstructionNode) *ConcreteProgramNode {
	p.Instructions = append(p.Instructions, instruction)
	return p
}

func (p *ConcreteProgramNode) AddDefinedType(definedType DefinedTypeNode) *ConcreteProgramNode {
	p.DefinedTypes = append(p.DefinedTypes, definedType)
	return p
}

func (p *ConcreteProgramNode) AddError(errNode ErrorNode) *ConcreteProgramNode {
	p.Errors = append(p.Errors, errNode)
	return p
}

func (p *ConcreteProgramNode) AddPda(pda PdaNode) *ConcreteProgramNode {
	p.Pdas = append(p.Pdas, pda)
	return p
}

func (p *ConcreteProgramNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":         string(p.kind),
		"name":         p.Name,
		"publicKey":    p.PublicKey,
		"version":      string(p.Version),
		"origin":       p.Origin,
		"docs":         p.Docs,
		"accounts":     p.Accounts,
		"instructions": p.Instructions,
		"definedTypes": p.DefinedTypes,
		"errors":       p.Errors,
		"pdas":         p.Pdas,
	}
	return json.Marshal(data)
}

// AccountNode represents an account definition
type AccountNode interface {
	Node
	GetName() string
	GetSize() *int
	GetDocs() *Docs
	GetData() TypeNode
	GetDiscriminators() []DiscriminatorNode
}

// ConcreteAccountNode is a concrete implementation of AccountNode
type ConcreteAccountNode struct {
	BaseJSONNode
	Name           string              `json:"name"`
	Size           *int                `json:"size,omitempty"`
	Docs           *Docs               `json:"docs,omitempty"`
	Data           TypeNode            `json:"data"`
	Pda            *LinkNode           `json:"pda,omitempty"`
	Discriminators []DiscriminatorNode `json:"discriminators,omitempty"`
}

func NewConcreteAccountNode(
	name string,
	data TypeNode,
) *ConcreteAccountNode {
	return &ConcreteAccountNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindAccount},
		},
		Name:           name,
		Data:           data,
		Discriminators: make([]DiscriminatorNode, 0),
	}
}

func (a *ConcreteAccountNode) GetName() string {
	return a.Name
}

func (a *ConcreteAccountNode) GetSize() *int {
	return a.Size
}

func (a *ConcreteAccountNode) GetDocs() *Docs {
	return a.Docs
}

func (a *ConcreteAccountNode) GetData() TypeNode {
	return a.Data
}
func (a *ConcreteAccountNode) GetDiscriminators() []DiscriminatorNode {
	return a.Discriminators
}

func (a *ConcreteAccountNode) Clone() Node {
	cloned := NewConcreteAccountNode(a.Name, a.Data.Clone().(TypeNode))
	cloned.Size = a.Size
	cloned.Docs = a.Docs
	if a.Pda != nil {
		pda := (*a.Pda).Clone().(LinkNode)
		cloned.Pda = &pda
	}
	for _, disc := range a.Discriminators {
		cloned.Discriminators = append(cloned.Discriminators, disc.Clone().(DiscriminatorNode))
	}
	return cloned
}

func (a *ConcreteAccountNode) Validate() error {
	if err := a.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if a.Name == "" {
		return fmt.Errorf("account name cannot be empty")
	}

	if a.Data == nil {
		return fmt.Errorf("account data cannot be nil")
	}

	if err := a.Data.Validate(); err != nil {
		return fmt.Errorf("invalid account data: %w", err)
	}

	if a.Pda != nil {
		if err := (*a.Pda).Validate(); err != nil {
			return fmt.Errorf("invalid account pda: %w", err)
		}
	}

	for i, disc := range a.Discriminators {
		if disc == nil {
			return fmt.Errorf("discriminator at index %d cannot be nil", i)
		}
		if err := disc.Validate(); err != nil {
			return fmt.Errorf("invalid discriminator at index %d: %w", i, err)
		}
	}

	return nil
}

func (a *ConcreteAccountNode) Children() []Node {
	children := []Node{a.Data}
	if a.Pda != nil {
		children = append(children, *a.Pda)
	}
	for _, disc := range a.Discriminators {
		children = append(children, disc)
	}
	return children
}

// Builder methods
func (a *ConcreteAccountNode) WithSize(size int) *ConcreteAccountNode {
	a.Size = &size
	return a
}

func (a *ConcreteAccountNode) WithDocs(docs Docs) *ConcreteAccountNode {
	a.Docs = &docs
	return a
}

func (a *ConcreteAccountNode) WithPda(pda LinkNode) *ConcreteAccountNode {
	a.Pda = &pda
	return a
}

func (a *ConcreteAccountNode) AddDiscriminator(disc DiscriminatorNode) *ConcreteAccountNode {
	a.Discriminators = append(a.Discriminators, disc)
	return a
}

func (a *ConcreteAccountNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":           string(a.kind),
		"name":           a.Name,
		"size":           a.Size,
		"docs":           a.Docs,
		"data":           a.Data,
		"pda":            a.Pda,
		"discriminators": a.Discriminators,
	}
	return json.Marshal(data)
}

// InstructionNode represents an instruction definition
type InstructionNode interface {
	Node
	GetName() string
	GetDocs() *Docs
	GetOptionalAccountStrategy() *OptionalAccountStrategy
	GetDiscriminators() []DiscriminatorNode
	GetArguments() []InstructionArgumentNode
	GetAccounts() []InstructionAccountNode
	GetRawDiscriminator() []byte
}

// ConcreteInstructionNode is a concrete implementation of InstructionNode
type ConcreteInstructionNode struct {
	BaseJSONNode
	Name                    string                             `json:"name"`
	Docs                    *Docs                              `json:"docs,omitempty"`
	OptionalAccountStrategy *OptionalAccountStrategy           `json:"optionalAccountStrategy,omitempty"`
	Accounts                []InstructionAccountNode           `json:"accounts"`
	Arguments               []InstructionArgumentNode          `json:"arguments"`
	ExtraArguments          []InstructionArgumentNode          `json:"extraArguments,omitempty"`
	RemainingAccounts       []InstructionRemainingAccountsNode `json:"remainingAccounts,omitempty"`
	ByteDeltas              []InstructionByteDeltaNode         `json:"byteDeltas,omitempty"`
	Discriminators          []DiscriminatorNode                `json:"discriminators,omitempty"`
	SubInstructions         []ConcreteInstructionNode          `json:"subInstructions,omitempty"`
	RawDiscriminator        []byte                             `json:"-"` // Raw discriminator bytes, not serialized
}

func NewConcreteInstructionNode(
	name string,
) *ConcreteInstructionNode {
	return &ConcreteInstructionNode{
		BaseJSONNode:      BaseJSONNode{BaseNode: BaseNode{kind: NodeKindInstruction}},
		Name:              name,
		Accounts:          make([]InstructionAccountNode, 0),
		Arguments:         make([]InstructionArgumentNode, 0),
		ExtraArguments:    make([]InstructionArgumentNode, 0),
		RemainingAccounts: make([]InstructionRemainingAccountsNode, 0),
		ByteDeltas:        make([]InstructionByteDeltaNode, 0),
		Discriminators:    make([]DiscriminatorNode, 0),
		SubInstructions:   make([]ConcreteInstructionNode, 0),
		RawDiscriminator:  make([]byte, 0),
	}
}

// WithRawDiscriminator sets the raw discriminator bytes
func (i *ConcreteInstructionNode) WithRawDiscriminator(discriminator []byte) *ConcreteInstructionNode {
	i.RawDiscriminator = make([]byte, len(discriminator))
	copy(i.RawDiscriminator, discriminator)
	return i
}

// GetRawDiscriminator returns the raw discriminator bytes
func (i *ConcreteInstructionNode) GetRawDiscriminator() []byte {
	return i.RawDiscriminator
}

func (i *ConcreteInstructionNode) GetName() string {
	return i.Name
}

func (i *ConcreteInstructionNode) GetDocs() *Docs {
	return i.Docs
}

func (i *ConcreteInstructionNode) GetOptionalAccountStrategy() *OptionalAccountStrategy {
	return i.OptionalAccountStrategy
}

func (i *ConcreteInstructionNode) GetDiscriminators() []DiscriminatorNode {
	return i.Discriminators
}

func (i *ConcreteInstructionNode) GetArguments() []InstructionArgumentNode {
	return i.Arguments
}

func (i *ConcreteInstructionNode) GetAccounts() []InstructionAccountNode {
	return i.Accounts
}

func (i *ConcreteInstructionNode) Clone() Node {
	cloned := NewConcreteInstructionNode(i.Name)
	cloned.Docs = i.Docs
	cloned.OptionalAccountStrategy = i.OptionalAccountStrategy

	for _, account := range i.Accounts {
		cloned.Accounts = append(cloned.Accounts, account.Clone().(InstructionAccountNode))
	}
	for _, arg := range i.Arguments {
		cloned.Arguments = append(cloned.Arguments, arg.Clone().(InstructionArgumentNode))
	}
	for _, extraArg := range i.ExtraArguments {
		cloned.ExtraArguments = append(cloned.ExtraArguments, extraArg.Clone().(InstructionArgumentNode))
	}
	for _, remaining := range i.RemainingAccounts {
		cloned.RemainingAccounts = append(cloned.RemainingAccounts, remaining.Clone().(InstructionRemainingAccountsNode))
	}
	for _, delta := range i.ByteDeltas {
		cloned.ByteDeltas = append(cloned.ByteDeltas, delta.Clone().(InstructionByteDeltaNode))
	}
	for _, disc := range i.Discriminators {
		cloned.Discriminators = append(cloned.Discriminators, disc.Clone().(DiscriminatorNode))
	}
	for _, sub := range i.SubInstructions {
		cloned.SubInstructions = append(cloned.SubInstructions, *sub.Clone().(*ConcreteInstructionNode))
	}

	return cloned
}

func (i *ConcreteInstructionNode) Validate() error {
	if err := i.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if i.Name == "" {
		return fmt.Errorf("instruction name cannot be empty")
	}

	// Validate all child nodes
	for idx, account := range i.Accounts {
		if account == nil {
			return fmt.Errorf("account at index %d cannot be nil", idx)
		}
		if err := account.Validate(); err != nil {
			return fmt.Errorf("invalid account at index %d: %w", idx, err)
		}
	}

	for idx, arg := range i.Arguments {
		if arg == nil {
			return fmt.Errorf("argument at index %d cannot be nil", idx)
		}
		if err := arg.Validate(); err != nil {
			return fmt.Errorf("invalid argument at index %d: %w", idx, err)
		}
	}

	for idx, extraArg := range i.ExtraArguments {
		if extraArg == nil {
			return fmt.Errorf("extra argument at index %d cannot be nil", idx)
		}
		if err := extraArg.Validate(); err != nil {
			return fmt.Errorf("invalid extra argument at index %d: %w", idx, err)
		}
	}

	return nil
}

func (i *ConcreteInstructionNode) Children() []Node {
	children := make([]Node, 0)
	for _, account := range i.Accounts {
		children = append(children, account)
	}
	for _, arg := range i.Arguments {
		children = append(children, arg)
	}
	for _, extraArg := range i.ExtraArguments {
		children = append(children, extraArg)
	}
	for _, remaining := range i.RemainingAccounts {
		children = append(children, remaining)
	}
	for _, delta := range i.ByteDeltas {
		children = append(children, delta)
	}
	for _, disc := range i.Discriminators {
		children = append(children, disc)
	}
	for _, sub := range i.SubInstructions {
		children = append(children, &sub)
	}
	return children
}

// Builder methods for instruction
func (i *ConcreteInstructionNode) WithDocs(docs Docs) *ConcreteInstructionNode {
	i.Docs = &docs
	return i
}

func (i *ConcreteInstructionNode) WithOptionalAccountStrategy(strategy OptionalAccountStrategy) *ConcreteInstructionNode {
	i.OptionalAccountStrategy = &strategy
	return i
}

func (i *ConcreteInstructionNode) AddAccount(account InstructionAccountNode) *ConcreteInstructionNode {
	i.Accounts = append(i.Accounts, account)
	return i
}

func (i *ConcreteInstructionNode) AddArgument(argument InstructionArgumentNode) *ConcreteInstructionNode {
	i.Arguments = append(i.Arguments, argument)
	return i
}

func (i *ConcreteInstructionNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":                    string(i.kind),
		"name":                    i.Name,
		"docs":                    i.Docs,
		"optionalAccountStrategy": i.OptionalAccountStrategy,
		"accounts":                i.Accounts,
		"arguments":               i.Arguments,
		"extraArguments":          i.ExtraArguments,
		"remainingAccounts":       i.RemainingAccounts,
		"byteDeltas":              i.ByteDeltas,
		"discriminators":          i.Discriminators,
		"subInstructions":         i.SubInstructions,
	}
	return json.Marshal(data)
}
