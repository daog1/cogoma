package node_types

// ProgramNodeBuilder provides a fluent API for building program nodes
type ProgramNodeBuilder struct {
	program *ConcreteProgramNode
}

func NewProgramNodeBuilder(name string, publicKey string, version ProgramVersion) *ProgramNodeBuilder {
	return &ProgramNodeBuilder{
		program: NewConcreteProgramNode(name, publicKey, version),
	}
}

func (b *ProgramNodeBuilder) WithOrigin(origin Origin) *ProgramNodeBuilder {
	b.program.WithOrigin(origin)
	return b
}

func (b *ProgramNodeBuilder) WithDocs(docs Docs) *ProgramNodeBuilder {
	b.program.WithDocs(docs)
	return b
}

func (b *ProgramNodeBuilder) AddAccount(account AccountNode) *ProgramNodeBuilder {
	b.program.AddAccount(account)
	return b
}

func (b *ProgramNodeBuilder) AddInstruction(instruction InstructionNode) *ProgramNodeBuilder {
	b.program.AddInstruction(instruction)
	return b
}

func (b *ProgramNodeBuilder) AddDefinedType(definedType DefinedTypeNode) *ProgramNodeBuilder {
	b.program.AddDefinedType(definedType)
	return b
}

func (b *ProgramNodeBuilder) AddError(err ErrorNode) *ProgramNodeBuilder {
	b.program.AddError(err)
	return b
}

func (b *ProgramNodeBuilder) AddPda(pda PdaNode) *ProgramNodeBuilder {
	b.program.AddPda(pda)
	return b
}

func (b *ProgramNodeBuilder) Build() *ConcreteProgramNode {
	return b.program
}
