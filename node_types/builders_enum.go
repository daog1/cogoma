package node_types

import (
	"fmt"
)

// NodeFactory implementations
type NumberTypeNodeFactory struct{}

func (f *NumberTypeNodeFactory) Create() Node {
	return NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)
}

func (f *NumberTypeNodeFactory) CreateFromData(data interface{}) (Node, error) {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid data format for NumberTypeNode")
	}

	format, ok1 := dataMap["format"].(NumberFormat)
	endian, ok2 := dataMap["endian"].(Endianness)

	if !ok1 || !ok2 {
		return nil, fmt.Errorf("missing format or endian in data")
	}

	return NewNumberTypeNode(format, endian), nil
}

type StringTypeNodeFactory struct{}

func (f *StringTypeNodeFactory) Create() Node {
	return NewStringTypeNode(BytesEncodingUtf8)
}

func (f *StringTypeNodeFactory) CreateFromData(data interface{}) (Node, error) {
	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid data format for StringTypeNode")
	}

	encoding, ok := dataMap["encoding"].(BytesEncoding)
	if !ok {
		return nil, fmt.Errorf("missing encoding in data")
	}

	return NewStringTypeNode(encoding), nil
}

type PublicKeyTypeNodeFactory struct{}

func (f *PublicKeyTypeNodeFactory) Create() Node {
	return NewPublicKeyTypeNode()
}

func (f *PublicKeyTypeNodeFactory) CreateFromData(data interface{}) (Node, error) {
	return NewPublicKeyTypeNode(), nil
}

// EnumTypeNodeBuilder provides a fluent API for building enum type nodes
type EnumTypeNodeBuilder struct {
	variants []EnumVariantTypeNode
	size     *NumberTypeNode
}

func NewEnumTypeNodeBuilder() *EnumTypeNodeBuilder {
	return &EnumTypeNodeBuilder{
		variants: make([]EnumVariantTypeNode, 0),
	}
}

func (b *EnumTypeNodeBuilder) AddVariant(variant EnumVariantTypeNode) *EnumTypeNodeBuilder {
	b.variants = append(b.variants, variant)
	return b
}

func (b *EnumTypeNodeBuilder) WithSize(size NumberTypeNode) *EnumTypeNodeBuilder {
	b.size = &size
	return b
}

func (b *EnumTypeNodeBuilder) Build() (*EnumTypeNode, error) {
	if len(b.variants) == 0 {
		return nil, fmt.Errorf("enum type must have at least one variant")
	}

	enum := NewEnumTypeNode(b.variants...)
	if b.size != nil {
		enum = enum.WithSize(*b.size)
	}
	return enum, nil
}

// MapTypeNodeBuilder provides a fluent API for building map type nodes
type MapTypeNodeBuilder struct {
	key   TypeNode
	value TypeNode
	count CountNode
}

func NewMapTypeNodeBuilder() *MapTypeNodeBuilder {
	return &MapTypeNodeBuilder{}
}

func (b *MapTypeNodeBuilder) WithKey(key TypeNode) *MapTypeNodeBuilder {
	b.key = key
	return b
}

func (b *MapTypeNodeBuilder) WithValue(value TypeNode) *MapTypeNodeBuilder {
	b.value = value
	return b
}

func (b *MapTypeNodeBuilder) WithCount(count CountNode) *MapTypeNodeBuilder {
	b.count = count
	return b
}

func (b *MapTypeNodeBuilder) Build() (*MapTypeNode, error) {
	if b.key == nil {
		return nil, fmt.Errorf("map key type cannot be nil")
	}
	if b.value == nil {
		return nil, fmt.Errorf("map value type cannot be nil")
	}

	// If no count is specified, use a remainder count node for backward compatibility
	if b.count == nil {
		b.count = NewRemainderCountNode()
	}

	return NewMapTypeNode(b.key, b.value, b.count), nil
}

// SetTypeNodeBuilder provides a fluent API for building set type nodes
type SetTypeNodeBuilder struct {
	item  TypeNode
	count CountNode
}

func NewSetTypeNodeBuilder() *SetTypeNodeBuilder {
	return &SetTypeNodeBuilder{}
}

func (b *SetTypeNodeBuilder) WithItem(item TypeNode) *SetTypeNodeBuilder {
	b.item = item
	return b
}

func (b *SetTypeNodeBuilder) WithCount(count CountNode) *SetTypeNodeBuilder {
	b.count = count
	return b
}

func (b *SetTypeNodeBuilder) Build() (*SetTypeNode, error) {
	if b.item == nil {
		return nil, fmt.Errorf("set item type cannot be nil")
	}

	if b.count == nil {
		// Default to remainder count if not specified
		b.count = NewRemainderCountNode()
	}

	return NewSetTypeNode(b.item, b.count), nil
}

// TupleTypeNodeBuilder provides a fluent API for building tuple type nodes
type TupleTypeNodeBuilder struct {
	items []TypeNode
}

func NewTupleTypeNodeBuilder() *TupleTypeNodeBuilder {
	return &TupleTypeNodeBuilder{
		items: make([]TypeNode, 0),
	}
}

func (b *TupleTypeNodeBuilder) AddItem(item TypeNode) *TupleTypeNodeBuilder {
	b.items = append(b.items, item)
	return b
}

func (b *TupleTypeNodeBuilder) Build() *TupleTypeNode {
	return NewTupleTypeNode(b.items...)
}

// PreOffsetTypeNodeBuilder provides a fluent API for building pre-offset type nodes
type PreOffsetTypeNodeBuilder struct {
	offset   int
	strategy *string
	typ      TypeNode
}

func NewPreOffsetTypeNodeBuilder() *PreOffsetTypeNodeBuilder {
	return &PreOffsetTypeNodeBuilder{}
}

func (b *PreOffsetTypeNodeBuilder) WithOffset(offset int) *PreOffsetTypeNodeBuilder {
	b.offset = offset
	return b
}

func (b *PreOffsetTypeNodeBuilder) WithStrategy(strategy string) *PreOffsetTypeNodeBuilder {
	b.strategy = &strategy
	return b
}

func (b *PreOffsetTypeNodeBuilder) WithType(typ TypeNode) *PreOffsetTypeNodeBuilder {
	b.typ = typ
	return b
}

func (b *PreOffsetTypeNodeBuilder) Build() (*PreOffsetTypeNode, error) {
	if b.typ == nil {
		return nil, fmt.Errorf("pre-offset type cannot be nil")
	}

	if b.strategy != nil {
		return NewPreOffsetTypeNode(b.typ, b.offset, *b.strategy), nil
	}
	return NewPreOffsetTypeNode(b.typ, b.offset), nil
}

// SizePrefixTypeNodeBuilder provides a fluent API for building size prefix type nodes
type SizePrefixTypeNodeBuilder struct {
	typ    TypeNode
	prefix TypeNode
}

func NewSizePrefixTypeNodeBuilder() *SizePrefixTypeNodeBuilder {
	return &SizePrefixTypeNodeBuilder{}
}

func (b *SizePrefixTypeNodeBuilder) WithType(typ TypeNode) *SizePrefixTypeNodeBuilder {
	b.typ = typ
	return b
}

func (b *SizePrefixTypeNodeBuilder) WithPrefix(prefix TypeNode) *SizePrefixTypeNodeBuilder {
	b.prefix = prefix
	return b
}

func (b *SizePrefixTypeNodeBuilder) Build() (*SizePrefixTypeNode, error) {
	if b.typ == nil {
		return nil, fmt.Errorf("size prefix inner type cannot be nil")
	}
	if b.prefix == nil {
		return nil, fmt.Errorf("size prefix prefix type cannot be nil")
	}
	return NewSizePrefixTypeNode(b.typ, b.prefix), nil
}
