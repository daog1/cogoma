package node_types

import (
	"fmt"
)

// EnumEmptyVariantTypeNodeBuilder provides a fluent API for building enum empty variant type nodes
type EnumEmptyVariantTypeNodeBuilder struct {
	name          string
	discriminator *int
	docs          *Docs
}

func NewEnumEmptyVariantTypeNodeBuilder() *EnumEmptyVariantTypeNodeBuilder {
	return &EnumEmptyVariantTypeNodeBuilder{}
}

func (b *EnumEmptyVariantTypeNodeBuilder) WithName(name string) *EnumEmptyVariantTypeNodeBuilder {
	b.name = name
	return b
}

func (b *EnumEmptyVariantTypeNodeBuilder) WithDiscriminator(discriminator int) *EnumEmptyVariantTypeNodeBuilder {
	b.discriminator = &discriminator
	return b
}

func (b *EnumEmptyVariantTypeNodeBuilder) WithDocs(docs Docs) *EnumEmptyVariantTypeNodeBuilder {
	b.docs = &docs
	return b
}

func (b *EnumEmptyVariantTypeNodeBuilder) Build() (*EnumEmptyVariantTypeNode, error) {
	if b.name == "" {
		return nil, fmt.Errorf("enum variant name cannot be empty")
	}

	var variant *EnumEmptyVariantTypeNode
	if b.discriminator != nil {
		variant = NewEnumEmptyVariantTypeNodeWithDiscriminator(b.name, *b.discriminator)
	} else {
		variant = NewEnumEmptyVariantTypeNode(b.name)
	}

	if b.docs != nil {
		variant.WithDocs(*b.docs)
	}

	return variant, nil
}

// EnumStructVariantTypeNodeBuilder provides a fluent API for building enum struct variant type nodes
type EnumStructVariantTypeNodeBuilder struct {
	name          string
	structType    NestedTypeNode
	discriminator *int
	docs          *Docs
}

func NewEnumStructVariantTypeNodeBuilder() *EnumStructVariantTypeNodeBuilder {
	return &EnumStructVariantTypeNodeBuilder{}
}

func (b *EnumStructVariantTypeNodeBuilder) WithName(name string) *EnumStructVariantTypeNodeBuilder {
	b.name = name
	return b
}

func (b *EnumStructVariantTypeNodeBuilder) WithStruct(structType NestedTypeNode) *EnumStructVariantTypeNodeBuilder {
	b.structType = structType
	return b
}

func (b *EnumStructVariantTypeNodeBuilder) WithDiscriminator(discriminator int) *EnumStructVariantTypeNodeBuilder {
	b.discriminator = &discriminator
	return b
}

func (b *EnumStructVariantTypeNodeBuilder) WithDocs(docs Docs) *EnumStructVariantTypeNodeBuilder {
	b.docs = &docs
	return b
}

func (b *EnumStructVariantTypeNodeBuilder) Build() (*EnumStructVariantTypeNode, error) {
	if b.name == "" {
		return nil, fmt.Errorf("enum variant name cannot be empty")
	}

	if b.structType == nil {
		return nil, fmt.Errorf("enum struct variant must have a struct type")
	}

	var variant *EnumStructVariantTypeNode
	if b.discriminator != nil {
		variant = NewEnumStructVariantTypeNodeWithDiscriminator(b.name, b.structType, *b.discriminator)
	} else {
		variant = NewEnumStructVariantTypeNode(b.name, b.structType)
	}

	if b.docs != nil {
		variant.WithDocs(*b.docs)
	}

	return variant, nil
}

// EnumTupleVariantTypeNodeBuilder provides a fluent API for building enum tuple variant type nodes
type EnumTupleVariantTypeNodeBuilder struct {
	name          string
	tupleType     NestedTypeNode
	discriminator *int
	docs          *Docs
}

func NewEnumTupleVariantTypeNodeBuilder() *EnumTupleVariantTypeNodeBuilder {
	return &EnumTupleVariantTypeNodeBuilder{}
}

func (b *EnumTupleVariantTypeNodeBuilder) WithName(name string) *EnumTupleVariantTypeNodeBuilder {
	b.name = name
	return b
}

func (b *EnumTupleVariantTypeNodeBuilder) WithTuple(tupleType NestedTypeNode) *EnumTupleVariantTypeNodeBuilder {
	b.tupleType = tupleType
	return b
}

func (b *EnumTupleVariantTypeNodeBuilder) WithDiscriminator(discriminator int) *EnumTupleVariantTypeNodeBuilder {
	b.discriminator = &discriminator
	return b
}

func (b *EnumTupleVariantTypeNodeBuilder) WithDocs(docs Docs) *EnumTupleVariantTypeNodeBuilder {
	b.docs = &docs
	return b
}

func (b *EnumTupleVariantTypeNodeBuilder) Build() (*EnumTupleVariantTypeNode, error) {
	if b.name == "" {
		return nil, fmt.Errorf("enum variant name cannot be empty")
	}

	if b.tupleType == nil {
		return nil, fmt.Errorf("enum tuple variant must have a tuple type")
	}

	var variant *EnumTupleVariantTypeNode
	if b.discriminator != nil {
		variant = NewEnumTupleVariantTypeNodeWithDiscriminator(b.name, b.tupleType, *b.discriminator)
	} else {
		variant = NewEnumTupleVariantTypeNode(b.name, b.tupleType)
	}

	if b.docs != nil {
		variant.WithDocs(*b.docs)
	}

	return variant, nil
}
