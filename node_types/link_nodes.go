package node_types

import (
	"encoding/json"
	"fmt"
)

// LinkNode represents a link node
type LinkNode interface {
	Node
	GetName() string
}

// BaseLinkNode provides common functionality for link nodes
type BaseLinkNode struct {
	BaseJSONNode
	Name string `json:"name"`
}

func (b *BaseLinkNode) GetName() string {
	return b.Name
}

func (b *BaseLinkNode) Validate() error {
	if err := b.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if b.Name == "" {
		return fmt.Errorf("link name cannot be empty")
	}

	return nil
}

// BaseLinkNode doesn't have a Program field, only specific link nodes do
// These methods should be implemented by the specific link node types

// DefinedTypeLinkNode represents a link to a defined type
type DefinedTypeLinkNode struct {
	BaseLinkNode
	Program *ProgramLinkNode `json:"program,omitempty"`
}

func NewDefinedTypeLinkNode(name string) *DefinedTypeLinkNode {
	return &DefinedTypeLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindDefinedTypeLink},
			},
			Name: name,
		},
	}
}

func NewDefinedTypeLinkNodeWithProgram(name string, program *ProgramLinkNode) *DefinedTypeLinkNode {
	return &DefinedTypeLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindDefinedTypeLink},
			},
			Name: name,
		},
		Program: program,
	}
}

// GetTypeInfo returns type information for the link node.
// Since the actual type is resolved at runtime, we return a default TypeInfo.
func (d *DefinedTypeLinkNode) GetTypeInfo() TypeInfo {
	// Link nodes are typically nullable since they may reference non-existent types
	// and their size is not known at compile time
	return TypeInfo{
		IsNullable: true,
		IsSized:    false,
		Size:       nil,
	}
}

func (d *DefinedTypeLinkNode) Clone() Node {
	clone := NewDefinedTypeLinkNode(d.Name)
	clone.Program = d.Program
	return clone
}

func (d *DefinedTypeLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(d.kind),
		"name":    d.Name,
		"program": d.Program,
	}
	return json.Marshal(data)
}

func (d *DefinedTypeLinkNode) WithProgram(program *ProgramLinkNode) *DefinedTypeLinkNode {
	d.Program = program
	return d
}

func (d *DefinedTypeLinkNode) GetProgram() *ProgramLinkNode {
	return d.Program
}

// ProgramLinkNode represents a link to a program
type ProgramLinkNode struct {
	BaseLinkNode
}

func NewProgramLinkNode(name string) *ProgramLinkNode {
	return &ProgramLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindProgramLink},
			},
			Name: name,
		},
	}
}

func (p *ProgramLinkNode) Clone() Node {
	clone := NewProgramLinkNode(p.Name)
	return clone
}

func (p *ProgramLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(p.kind),
		"name": p.Name,
	}
	return json.Marshal(data)
}

// AccountLinkNode represents a link to an account
type AccountLinkNode struct {
	BaseLinkNode
	Program *ProgramLinkNode `json:"program,omitempty"`
}

func NewAccountLinkNode(name string) *AccountLinkNode {
	return &AccountLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindAccountLink},
			},
			Name: name,
		},
	}
}

func NewAccountLinkNodeWithProgram(name string, program *ProgramLinkNode) *AccountLinkNode {
	return &AccountLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindAccountLink},
			},
			Name: name,
		},
		Program: program,
	}
}

func (a *AccountLinkNode) Clone() Node {
	clone := NewAccountLinkNode(a.Name)
	clone.Program = a.Program
	return clone
}

func (a *AccountLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(a.kind),
		"name":    a.Name,
		"program": a.Program,
	}
	return json.Marshal(data)
}

func (a *AccountLinkNode) WithProgram(program *ProgramLinkNode) *AccountLinkNode {
	a.Program = program
	return a
}

func (a *AccountLinkNode) GetProgram() *ProgramLinkNode {
	return a.Program
}

// PdaLinkNode represents a link to a PDA
type PdaLinkNode struct {
	BaseLinkNode
	Program *ProgramLinkNode `json:"program,omitempty"`
}

func NewPdaLinkNode(name string) *PdaLinkNode {
	return &PdaLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPdaLink},
			},
			Name: name,
		},
	}
}

func NewPdaLinkNodeWithProgram(name string, program *ProgramLinkNode) *PdaLinkNode {
	return &PdaLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPdaLink},
			},
			Name: name,
		},
		Program: program,
	}
}

func (p *PdaLinkNode) Clone() Node {
	clone := NewPdaLinkNode(p.Name)
	clone.Program = p.Program
	return clone
}

func (p *PdaLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(p.kind),
		"name":    p.Name,
		"program": p.Program,
	}
	return json.Marshal(data)
}

func (p *PdaLinkNode) WithProgram(program *ProgramLinkNode) *PdaLinkNode {
	p.Program = program
	return p
}

func (p *PdaLinkNode) GetProgram() *ProgramLinkNode {
	return p.Program
}

// InstructionLinkNode represents a link to an instruction
type InstructionLinkNode struct {
	BaseLinkNode
	Program *ProgramLinkNode `json:"program,omitempty"`
}

func NewInstructionLinkNode(name string) *InstructionLinkNode {
	return &InstructionLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindInstructionLink},
			},
			Name: name,
		},
	}
}

func NewInstructionLinkNodeWithProgram(name string, program *ProgramLinkNode) *InstructionLinkNode {
	return &InstructionLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindInstructionLink},
			},
			Name: name,
		},
		Program: program,
	}
}

func (i *InstructionLinkNode) Clone() Node {
	clone := NewInstructionLinkNode(i.Name)
	clone.Program = i.Program
	return clone
}

func (i *InstructionLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(i.kind),
		"name":    i.Name,
		"program": i.Program,
	}
	return json.Marshal(data)
}

func (i *InstructionLinkNode) WithProgram(program *ProgramLinkNode) *InstructionLinkNode {
	i.Program = program
	return i
}

func (i *InstructionLinkNode) GetProgram() *ProgramLinkNode {
	return i.Program
}

// InstructionAccountLinkNode represents a link to an instruction account
type InstructionAccountLinkNode struct {
	BaseLinkNode
	Instruction *InstructionLinkNode `json:"instruction,omitempty"`
}

func NewInstructionAccountLinkNode(name string, instruction *InstructionLinkNode) *InstructionAccountLinkNode {
	return &InstructionAccountLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindInstructionAccountLink},
			},
			Name: name,
		},
		Instruction: instruction,
	}
}

func (i *InstructionAccountLinkNode) Clone() Node {
	clone := NewInstructionAccountLinkNode(i.Name, i.Instruction)
	return clone
}

func (i *InstructionAccountLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":        string(i.kind),
		"name":        i.Name,
		"instruction": i.Instruction,
	}
	return json.Marshal(data)
}

// InstructionArgumentLinkNode represents a link to an instruction argument
type InstructionArgumentLinkNode struct {
	BaseLinkNode
	Instruction *InstructionLinkNode `json:"instruction,omitempty"`
}

func NewInstructionArgumentLinkNode(name string, instruction *InstructionLinkNode) *InstructionArgumentLinkNode {
	return &InstructionArgumentLinkNode{
		BaseLinkNode: BaseLinkNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindInstructionArgumentLink},
			},
			Name: name,
		},
		Instruction: instruction,
	}
}

func (i *InstructionArgumentLinkNode) Clone() Node {
	clone := NewInstructionArgumentLinkNode(i.Name, i.Instruction)
	return clone
}

func (i *InstructionArgumentLinkNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":        string(i.kind),
		"name":        i.Name,
		"instruction": i.Instruction,
	}
	return json.Marshal(data)
}
