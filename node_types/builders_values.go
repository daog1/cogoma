package node_types

import (
	"fmt"
)

// ConstantValueNodeBuilder provides a fluent API for building constant value nodes
type ConstantValueNodeBuilder struct {
	valueType TypeNode
	value     ValueNode
}

func NewConstantValueNodeBuilder() *ConstantValueNodeBuilder {
	return &ConstantValueNodeBuilder{}
}

func (b *ConstantValueNodeBuilder) WithType(valueType TypeNode) *ConstantValueNodeBuilder {
	b.valueType = valueType
	return b
}

func (b *ConstantValueNodeBuilder) WithValue(value ValueNode) *ConstantValueNodeBuilder {
	b.value = value
	return b
}

func (b *ConstantValueNodeBuilder) Build() (*ConstantValueNode, error) {
	if b.valueType == nil {
		return nil, fmt.Errorf("constant value type cannot be nil")
	}
	if b.value == nil {
		return nil, fmt.Errorf("constant value cannot be nil")
	}
	return NewConstantValueNode(b.valueType, b.value), nil
}

// EnumValueNodeBuilder provides a fluent API for building enum value nodes
type EnumValueNodeBuilder struct {
	enumLink *DefinedTypeLinkNode
	variant  string
	value    ValueNode
}

func NewEnumValueNodeBuilder() *EnumValueNodeBuilder {
	return &EnumValueNodeBuilder{}
}

func (b *EnumValueNodeBuilder) WithType(enumLink *DefinedTypeLinkNode) *EnumValueNodeBuilder {
	b.enumLink = enumLink
	return b
}

func (b *EnumValueNodeBuilder) WithVariant(variant string) *EnumValueNodeBuilder {
	b.variant = variant
	return b
}

func (b *EnumValueNodeBuilder) WithValue(value ValueNode) *EnumValueNodeBuilder {
	b.value = value
	return b
}

func (b *EnumValueNodeBuilder) Build() (*EnumValueNode, error) {
	if b.enumLink == nil {
		return nil, fmt.Errorf("enum link cannot be nil")
	}
	if b.variant == "" {
		return nil, fmt.Errorf("enum variant cannot be empty")
	}
	return NewEnumValueNode(b.enumLink, b.variant, b.value), nil
}

// MapValueNodeBuilder provides a fluent API for building map value nodes
type MapValueNodeBuilder struct {
	mapType TypeNode
	entries []MapEntryValueNode
}

func NewMapValueNodeBuilder() *MapValueNodeBuilder {
	return &MapValueNodeBuilder{
		entries: make([]MapEntryValueNode, 0),
	}
}

func (b *MapValueNodeBuilder) WithType(mapType TypeNode) *MapValueNodeBuilder {
	b.mapType = mapType
	return b
}

func (b *MapValueNodeBuilder) AddEntry(key, value ValueNode) *MapValueNodeBuilder {
	entry := NewMapEntryValueNode(key, value)
	b.entries = append(b.entries, *entry)
	return b
}

func (b *MapValueNodeBuilder) Build() (*MapValueNode, error) {
	if b.mapType == nil {
		return nil, fmt.Errorf("map type cannot be nil")
	}
	return NewMapValueNode(b.mapType, b.entries...), nil
}

// SetValueNodeBuilder provides a fluent API for building set value nodes
type SetValueNodeBuilder struct {
	setType TypeNode
	items   []ValueNode
}

func NewSetValueNodeBuilder() *SetValueNodeBuilder {
	return &SetValueNodeBuilder{
		items: make([]ValueNode, 0),
	}
}

func (b *SetValueNodeBuilder) WithType(setType TypeNode) *SetValueNodeBuilder {
	b.setType = setType
	return b
}

func (b *SetValueNodeBuilder) AddItem(item ValueNode) *SetValueNodeBuilder {
	b.items = append(b.items, item)
	return b
}

func (b *SetValueNodeBuilder) Build() (*SetValueNode, error) {
	if b.setType == nil {
		return nil, fmt.Errorf("set type cannot be nil")
	}
	return NewSetValueNode(b.setType, b.items...), nil
}

// TupleValueNodeBuilder provides a fluent API for building tuple value nodes
type TupleValueNodeBuilder struct {
	tupleType TypeNode
	items     []ValueNode
}

func NewTupleValueNodeBuilder() *TupleValueNodeBuilder {
	return &TupleValueNodeBuilder{
		items: make([]ValueNode, 0),
	}
}

func (b *TupleValueNodeBuilder) WithType(tupleType TypeNode) *TupleValueNodeBuilder {
	b.tupleType = tupleType
	return b
}

func (b *TupleValueNodeBuilder) AddItem(item ValueNode) *TupleValueNodeBuilder {
	b.items = append(b.items, item)
	return b
}

func (b *TupleValueNodeBuilder) Build() (*TupleValueNode, error) {
	if b.tupleType == nil {
		return nil, fmt.Errorf("tuple type cannot be nil")
	}
	return NewTupleValueNode(b.tupleType, b.items...), nil
}
