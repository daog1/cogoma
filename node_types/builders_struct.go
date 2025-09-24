package node_types

import (
	"fmt"
)

// StructTypeNodeBuilder provides a fluent API for building struct type nodes
type StructTypeNodeBuilder struct {
	fields []*StructFieldTypeNode
}

func NewStructTypeNodeBuilder() *StructTypeNodeBuilder {
	return &StructTypeNodeBuilder{
		fields: make([]*StructFieldTypeNode, 0),
	}
}

func (b *StructTypeNodeBuilder) AddField(name string, fieldType TypeNode) *StructTypeNodeBuilder {
	field := NewStructFieldTypeNode(name, fieldType)
	b.fields = append(b.fields, field)
	return b
}

func (b *StructTypeNodeBuilder) AddFieldWithDefault(name string, fieldType TypeNode, defaultValue ValueNode, strategy DefaultValueStrategy) *StructTypeNodeBuilder {
	field := NewStructFieldTypeNode(name, fieldType).
		WithDefaultValue(defaultValue).
		WithDefaultValueStrategy(strategy)
	b.fields = append(b.fields, field)
	return b
}

func (b *StructTypeNodeBuilder) AddFieldWithDocs(name string, fieldType TypeNode, docs Docs) *StructTypeNodeBuilder {
	field := NewStructFieldTypeNode(name, fieldType).WithDocs(docs)
	b.fields = append(b.fields, field)
	return b
}

func (b *StructTypeNodeBuilder) Build() *StructTypeNode {
	return NewStructTypeNode(b.fields...)
}

// ArrayTypeNodeBuilder provides a fluent API for building array type nodes
type ArrayTypeNodeBuilder struct {
	itemType TypeNode
	count    CountNode
}

func NewArrayTypeNodeBuilder() *ArrayTypeNodeBuilder {
	return &ArrayTypeNodeBuilder{}
}

func (b *ArrayTypeNodeBuilder) WithItem(itemType TypeNode) *ArrayTypeNodeBuilder {
	b.itemType = itemType
	return b
}

func (b *ArrayTypeNodeBuilder) WithFixedCount(count int) *ArrayTypeNodeBuilder {
	b.count = NewFixedCountNode(count)
	return b
}

func (b *ArrayTypeNodeBuilder) WithCount(count CountNode) *ArrayTypeNodeBuilder {
	b.count = count
	return b
}

func (b *ArrayTypeNodeBuilder) Build() (*ArrayTypeNode, error) {
	if b.itemType == nil {
		return nil, fmt.Errorf("array item type cannot be nil")
	}
	if b.count == nil {
		return nil, fmt.Errorf("array count cannot be nil")
	}
	return NewArrayTypeNode(b.itemType, b.count), nil
}
