package node_types

import (
	"encoding/json"
	"fmt"
)

// TypeNode represents a type in the system
type TypeNode interface {
	Node
	GetTypeInfo() TypeInfo
}

// TypeInfo contains metadata about a type
type TypeInfo struct {
	IsNullable bool
	IsSized    bool
	Size       *int
}

// BaseTypeNode provides common functionality for type nodes
type BaseTypeNode struct {
	BaseJSONNode
	typeInfo TypeInfo
}

func (b *BaseTypeNode) GetTypeInfo() TypeInfo {
	return b.typeInfo
}

// NumberTypeNode represents numeric types
type NumberTypeNode struct {
	BaseTypeNode
	Format NumberFormat `json:"format"`
	Endian Endianness   `json:"endian"`
}

func NewNumberTypeNode(format NumberFormat, endian Endianness) *NumberTypeNode {
	size := format.GetBitSize() / 8
	return &NumberTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindNumberType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &size,
			},
		},
		Format: format,
		Endian: endian,
	}
}

func (n *NumberTypeNode) Clone() Node {
	return NewNumberTypeNode(n.Format, n.Endian)
}

func (n *NumberTypeNode) Validate() error {
	if err := n.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if n.Format == "" {
		return fmt.Errorf("number type format cannot be empty")
	}

	if n.Endian != EndiannessLittleEndian && n.Endian != EndiannessBigEndian {
		return fmt.Errorf("invalid endianness: %s", n.Endian)
	}

	return nil
}

func (n *NumberTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(n.kind),
		"format": string(n.Format),
		"endian": string(n.Endian),
	}
	return json.Marshal(data)
}

// StringTypeNode represents string types
type StringTypeNode struct {
	BaseTypeNode
	Encoding BytesEncoding `json:"encoding"`
}

func NewStringTypeNode(encoding BytesEncoding) *StringTypeNode {
	return &StringTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStringType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    false,
				Size:       nil,
			},
		},
		Encoding: encoding,
	}
}

func (s *StringTypeNode) Clone() Node {
	return NewStringTypeNode(s.Encoding)
}

func (s *StringTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Encoding == "" {
		return fmt.Errorf("string type encoding cannot be empty")
	}

	return nil
}

func (s *StringTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(s.kind),
		"encoding": string(s.Encoding),
	}
	return json.Marshal(data)
}

// BooleanTypeNode represents boolean types
type BooleanTypeNode struct {
	BaseTypeNode
	Size int `json:"size"`
}

func NewBooleanTypeNode(size int) *BooleanTypeNode {
	return &BooleanTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindBooleanType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &size,
			},
		},
		Size: size,
	}
}

func (b *BooleanTypeNode) Clone() Node {
	return NewBooleanTypeNode(b.Size)
}

func (b *BooleanTypeNode) Validate() error {
	if err := b.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if b.Size <= 0 {
		return fmt.Errorf("boolean type size must be positive: %d", b.Size)
	}

	return nil
}

func (b *BooleanTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(b.kind),
		"size": b.Size,
	}
	return json.Marshal(data)
}

// BytesTypeNode represents byte array types
type BytesTypeNode struct {
	BaseTypeNode
}

func NewBytesTypeNode() *BytesTypeNode {
	return &BytesTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindBytesType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    false,
				Size:       nil,
			},
		},
	}
}

func (b *BytesTypeNode) Clone() Node {
	return NewBytesTypeNode()
}

func (b *BytesTypeNode) Validate() error {
	return b.BaseTypeNode.Validate()
}

func (b *BytesTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(b.kind),
	}
	return json.Marshal(data)
}

// PublicKeyTypeNode represents public key types
type PublicKeyTypeNode struct {
	BaseTypeNode
}

func NewPublicKeyTypeNode() *PublicKeyTypeNode {
	size := 32 // Solana public keys are 32 bytes
	return &PublicKeyTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPublicKeyType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &size,
			},
		},
	}
}

func (p *PublicKeyTypeNode) Clone() Node {
	return NewPublicKeyTypeNode()
}

func (p *PublicKeyTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(p.kind),
	}
	return json.Marshal(data)
}

// StructFieldTypeNode represents a field in a struct
type StructFieldTypeNode struct {
	BaseTypeNode
	Name                 string                `json:"name"`
	Type                 TypeNode              `json:"type"`
	DefaultValueStrategy *DefaultValueStrategy `json:"defaultValueStrategy,omitempty"`
	Docs                 *Docs                 `json:"docs,omitempty"`
	DefaultValue         ValueNode             `json:"defaultValue,omitempty"`
}

func NewStructFieldTypeNode(name string, fieldType TypeNode) *StructFieldTypeNode {
	return &StructFieldTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStructFieldType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    fieldType.GetTypeInfo().IsSized,
				Size:       fieldType.GetTypeInfo().Size,
			},
		},
		Name: name,
		Type: fieldType,
	}
}

func (s *StructFieldTypeNode) Clone() Node {
	cloned := NewStructFieldTypeNode(s.Name, s.Type)
	cloned.DefaultValueStrategy = s.DefaultValueStrategy
	cloned.Docs = s.Docs
	cloned.DefaultValue = s.DefaultValue
	return cloned
}

func (s *StructFieldTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if s.Name == "" {
		return fmt.Errorf("struct field name cannot be empty")
	}

	if s.Type == nil {
		return fmt.Errorf("struct field type cannot be nil")
	}

	if err := s.Type.Validate(); err != nil {
		return fmt.Errorf("invalid field type: %w", err)
	}

	return nil
}

func (s *StructFieldTypeNode) WithDefaultValue(value ValueNode) *StructFieldTypeNode {
	s.DefaultValue = value
	return s
}

func (s *StructFieldTypeNode) WithDefaultValueStrategy(strategy DefaultValueStrategy) *StructFieldTypeNode {
	s.DefaultValueStrategy = &strategy
	return s
}

func (s *StructFieldTypeNode) WithDocs(docs Docs) *StructFieldTypeNode {
	s.Docs = &docs
	return s
}

func (s *StructFieldTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":                 string(s.kind),
		"name":                 s.Name,
		"type":                 s.Type,
		"docs":                 s.Docs,
		"defaultValueStrategy": s.DefaultValueStrategy,
		"defaultValue":         s.DefaultValue,
	}
	return json.Marshal(data)
}

// StructTypeNode represents struct types
type StructTypeNode struct {
	BaseTypeNode
	Fields []*StructFieldTypeNode `json:"fields"`
}

func NewStructTypeNode(fields ...*StructFieldTypeNode) *StructTypeNode {
	var totalSize *int
	isSized := true

	// Calculate total size if all fields are sized
	if len(fields) > 0 {
		size := 0
		for _, field := range fields {
			fieldInfo := field.GetTypeInfo()
			if !fieldInfo.IsSized || fieldInfo.Size == nil {
				isSized = false
				totalSize = nil
				break
			}
			size += *fieldInfo.Size
		}
		if isSized {
			totalSize = &size
		}
	}

	return &StructTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStructType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Fields: fields,
	}
}

func (s *StructTypeNode) Clone() Node {
	clonedFields := make([]*StructFieldTypeNode, len(s.Fields))
	for i, field := range s.Fields {
		clonedFields[i] = field.Clone().(*StructFieldTypeNode)
	}
	return NewStructTypeNode(clonedFields...)
}

func (s *StructTypeNode) Validate() error {
	if err := s.BaseTypeNode.Validate(); err != nil {
		return err
	}

	// Check for duplicate field names
	fieldNames := make(map[string]bool)
	for _, field := range s.Fields {
		name := field.Name
		if fieldNames[name] {
			return fmt.Errorf("duplicate field name: %s", name)
		}
		fieldNames[name] = true

		if err := field.Validate(); err != nil {
			return fmt.Errorf("invalid field %s: %w", name, err)
		}
	}

	return nil
}

func (s *StructTypeNode) Children() []Node {
	children := make([]Node, 0)
	for _, field := range s.Fields {
		children = append(children, field)
		children = append(children, field.Type)
	}
	return children
}

func (s *StructTypeNode) AddField(field *StructFieldTypeNode) *StructTypeNode {
	s.Fields = append(s.Fields, field)
	return s
}

func (s *StructTypeNode) GetFieldByName(name string) *StructFieldTypeNode {
	for _, field := range s.Fields {
		if field.Name == name {
			return field
		}
	}
	return nil
}

func (s *StructTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(s.kind),
		"fields": s.Fields,
	}
	return json.Marshal(data)
}

// ArrayTypeNode represents array types
type ArrayTypeNode struct {
	BaseTypeNode
	Item  TypeNode  `json:"item"`
	Count CountNode `json:"count"`
}

// CountNode represents different ways to count array elements
type CountNode interface {
	Node
	IsFixedSize() bool
	GetFixedSize() *int
}

// FixedCountNode represents a fixed-size count
type FixedCountNode struct {
	BaseNode
	Value int `json:"value"`
}

func NewFixedCountNode(value int) *FixedCountNode {
	return &FixedCountNode{
		BaseNode: BaseNode{kind: NodeKindFixedCountNode},
		Value:    value,
	}
}

func (f *FixedCountNode) Clone() Node {
	return NewFixedCountNode(f.Value)
}

func (f *FixedCountNode) IsFixedSize() bool {
	return true
}

func (f *FixedCountNode) GetFixedSize() *int {
	return &f.Value
}

func (f *FixedCountNode) Validate() error {
	if err := f.BaseNode.Validate(); err != nil {
		return err
	}

	if f.Value < 0 {
		return fmt.Errorf("fixed count value must be non-negative: %d", f.Value)
	}

	return nil
}

func (f *FixedCountNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(f.kind),
		"value": f.Value,
	}
	return json.Marshal(data)
}

func NewArrayTypeNode(item TypeNode, count CountNode) *ArrayTypeNode {
	var totalSize *int
	isSized := false

	// Calculate total size if both item and count are fixed size
	itemInfo := item.GetTypeInfo()
	if itemInfo.IsSized && itemInfo.Size != nil && count.IsFixedSize() {
		if countValue := count.GetFixedSize(); countValue != nil {
			size := (*itemInfo.Size) * (*countValue)
			totalSize = &size
			isSized = true
		}
	}

	return &ArrayTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindArrayType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Item:  item,
		Count: count,
	}
}

func (a *ArrayTypeNode) Clone() Node {
	return NewArrayTypeNode(a.Item, a.Count.Clone().(CountNode))
}

func (a *ArrayTypeNode) Validate() error {
	if err := a.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if a.Item == nil {
		return fmt.Errorf("array item type cannot be nil")
	}

	if err := a.Item.Validate(); err != nil {
		return fmt.Errorf("invalid array item type: %w", err)
	}

	if a.Count == nil {
		return fmt.Errorf("array count cannot be nil")
	}

	if err := a.Count.Validate(); err != nil {
		return fmt.Errorf("invalid array count: %w", err)
	}

	return nil
}

func (a *ArrayTypeNode) Children() []Node {
	return []Node{a.Item, a.Count}
}

func (a *ArrayTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(a.kind),
		"item":  a.Item,
		"count": a.Count,
	}
	return json.Marshal(data)
}

// OptionTypeNode represents optional types
type OptionTypeNode struct {
	BaseTypeNode
	Item   TypeNode       `json:"item"`
	Fixed  bool           `json:"fixed"`
	Prefix NumberTypeNode `json:"prefix"`
}

// NewOptionTypeNode creates a new option type node with default u8 prefix
func NewOptionTypeNode(item TypeNode) *OptionTypeNode {
	// Default prefix is u8 number type node
	defaultPrefix := NewNumberTypeNode(NumberFormatU8, EndiannessLittleEndian)

	return &OptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,
				IsSized:    false, // Options are typically not sized as they can be null
				Size:       nil,
			},
		},
		Item:   item,
		Fixed:  false,
		Prefix: *defaultPrefix,
	}
}

// NewOptionTypeNodeWithFixed creates a new option type node with fixed property and default u8 prefix
func NewOptionTypeNodeWithFixed(item TypeNode, fixed bool) *OptionTypeNode {
	// Default prefix is u8 number type node
	defaultPrefix := NewNumberTypeNode(NumberFormatU8, EndiannessLittleEndian)

	return &OptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,
				IsSized:    false, // Options are typically not sized as they can be null
				Size:       nil,
			},
		},
		Item:   item,
		Fixed:  fixed,
		Prefix: *defaultPrefix,
	}
}

// NewOptionTypeNodeWithPrefix creates a new option type node with a specific prefix
func NewOptionTypeNodeWithPrefix(item TypeNode, prefix NumberTypeNode) *OptionTypeNode {
	return &OptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,
				IsSized:    false, // Options are typically not sized as they can be null
				Size:       nil,
			},
		},
		Item:   item,
		Fixed:  false,
		Prefix: prefix,
	}
}

// NewOptionTypeNodeWithFixedAndPrefix creates a new option type node with fixed property and specific prefix
func NewOptionTypeNodeWithFixedAndPrefix(item TypeNode, fixed bool, prefix NumberTypeNode) *OptionTypeNode {
	return &OptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindOptionType},
			},
			typeInfo: TypeInfo{
				IsNullable: true,
				IsSized:    false, // Options are typically not sized as they can be null
				Size:       nil,
			},
		},
		Item:   item,
		Fixed:  fixed,
		Prefix: prefix,
	}
}

func (o *OptionTypeNode) Clone() Node {
	clone := &OptionTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: o.kind},
			},
			typeInfo: o.typeInfo,
		},
		Item:   o.Item.Clone().(TypeNode),
		Fixed:  o.Fixed,
		Prefix: *o.Prefix.Clone().(*NumberTypeNode),
	}
	return clone
}

func (o *OptionTypeNode) Validate() error {
	if err := o.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if o.Item == nil {
		return fmt.Errorf("option item type cannot be nil")
	}

	if err := o.Item.Validate(); err != nil {
		return fmt.Errorf("invalid option item type: %w", err)
	}

	if err := o.Prefix.Validate(); err != nil {
		return fmt.Errorf("invalid option prefix: %w", err)
	}

	return nil
}

func (o *OptionTypeNode) Children() []Node {
	return []Node{o.Item, &o.Prefix}
}

func (o *OptionTypeNode) GetItem() TypeNode {
	return o.Item
}

func (o *OptionTypeNode) GetFixed() bool {
	return o.Fixed
}

func (o *OptionTypeNode) GetPrefix() NumberTypeNode {
	return o.Prefix
}

func (o *OptionTypeNode) SetFixed(fixed bool) {
	o.Fixed = fixed
}

func (o *OptionTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(o.kind),
		"item":   o.Item,
		"fixed":  o.Fixed,
		"prefix": o.Prefix,
	}
	return json.Marshal(data)
}
