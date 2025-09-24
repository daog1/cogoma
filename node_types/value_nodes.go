package node_types

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/mr-tron/base58"
)

// ValueNode represents a value in the system
type ValueNode interface {
	Node
	GetValue() interface{}
	GetValueType() TypeNode
}

// BaseValueNode provides common functionality for value nodes
type BaseValueNode struct {
	BaseJSONNode
	valueType TypeNode
}

func (b *BaseValueNode) GetValueType() TypeNode {
	return b.valueType
}

// NumberValueNode represents numeric values
type NumberValueNode struct {
	BaseValueNode
	Number float64 `json:"number"`
}

func NewNumberValueNode(number float64, numberType *NumberTypeNode) *NumberValueNode {
	return &NumberValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindNumberValue},
			},
			valueType: numberType,
		},
		Number: number,
	}
}

func (n *NumberValueNode) GetValue() interface{} {
	return n.Number
}

func (n *NumberValueNode) Clone() Node {
	return NewNumberValueNode(n.Number, n.valueType.(*NumberTypeNode))
}

func (n *NumberValueNode) Validate() error {
	if err := n.BaseValueNode.Validate(); err != nil {
		return err
	}

	if n.valueType == nil {
		return fmt.Errorf("number value must have a type")
	}

	numberType, ok := n.valueType.(*NumberTypeNode)
	if !ok {
		return fmt.Errorf("number value type must be NumberTypeNode")
	}

	// Validate number is within range for the type
	if err := n.validateNumberRange(numberType); err != nil {
		return err
	}

	return nil
}

func (n *NumberValueNode) validateNumberRange(numberType *NumberTypeNode) error {
	switch numberType.Format {
	case NumberFormatU8:
		if n.Number < 0 || n.Number > 255 {
			return fmt.Errorf("u8 value out of range: %f", n.Number)
		}
	case NumberFormatI8:
		if n.Number < -128 || n.Number > 127 {
			return fmt.Errorf("i8 value out of range: %f", n.Number)
		}
	case NumberFormatU16:
		if n.Number < 0 || n.Number > 65535 {
			return fmt.Errorf("u16 value out of range: %f", n.Number)
		}
	case NumberFormatI16:
		if n.Number < -32768 || n.Number > 32767 {
			return fmt.Errorf("i16 value out of range: %f", n.Number)
		}
	case NumberFormatU32:
		if n.Number < 0 || n.Number > 4294967295 {
			return fmt.Errorf("u32 value out of range: %f", n.Number)
		}
	case NumberFormatI32:
		if n.Number < -2147483648 || n.Number > 2147483647 {
			return fmt.Errorf("i32 value out of range: %f", n.Number)
		}
		// For u64, i64, u128, i128, f32, f64 we skip validation for simplicity
	}
	return nil
}

func (n *NumberValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(n.kind),
		"number": n.Number,
	}
	return json.Marshal(data)
}

// StringValueNode represents string values
type StringValueNode struct {
	BaseValueNode
	String string `json:"string"`
}

func NewStringValueNode(str string, stringType *StringTypeNode) *StringValueNode {
	return &StringValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStringValue},
			},
			valueType: stringType,
		},
		String: str,
	}
}

func (s *StringValueNode) GetValue() interface{} {
	return s.String
}

func (s *StringValueNode) Clone() Node {
	return NewStringValueNode(s.String, s.valueType.(*StringTypeNode))
}

func (s *StringValueNode) Validate() error {
	if err := s.BaseValueNode.Validate(); err != nil {
		return err
	}

	if s.valueType == nil {
		return fmt.Errorf("string value must have a type")
	}

	_, ok := s.valueType.(*StringTypeNode)
	if !ok {
		return fmt.Errorf("string value type must be StringTypeNode")
	}

	return nil
}

func (s *StringValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(s.kind),
		"string": s.String,
	}
	return json.Marshal(data)
}

// BooleanValueNode represents boolean values
type BooleanValueNode struct {
	BaseValueNode
	Boolean bool `json:"boolean"`
}

func NewBooleanValueNode(boolean bool, booleanType *BooleanTypeNode) *BooleanValueNode {
	return &BooleanValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindBooleanValue},
			},
			valueType: booleanType,
		},
		Boolean: boolean,
	}
}

func (b *BooleanValueNode) GetValue() interface{} {
	return b.Boolean
}

func (b *BooleanValueNode) Clone() Node {
	return NewBooleanValueNode(b.Boolean, b.valueType.(*BooleanTypeNode))
}

func (b *BooleanValueNode) Validate() error {
	if err := b.BaseValueNode.Validate(); err != nil {
		return err
	}

	if b.valueType == nil {
		return fmt.Errorf("boolean value must have a type")
	}

	_, ok := b.valueType.(*BooleanTypeNode)
	if !ok {
		return fmt.Errorf("boolean value type must be BooleanTypeNode")
	}

	return nil
}

func (b *BooleanValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":    string(b.kind),
		"boolean": b.Boolean,
	}
	return json.Marshal(data)
}

// BytesValueNode represents byte array values
type BytesValueNode struct {
	BaseValueNode
	Data     string        `json:"data"`
	Encoding BytesEncoding `json:"encoding"`
}

func NewBytesValueNode(encoding BytesEncoding, data string) *BytesValueNode {
	return &BytesValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindBytesValue},
			},
		},
		Data:     data,
		Encoding: encoding,
	}
}

// NewBytesValueNodeFromBytes creates a new BytesValueNode from raw bytes
func NewBytesValueNodeFromBytes(bytes []byte, bytesType *BytesTypeNode) *BytesValueNode {
	// Default to base64 encoding for raw bytes
	encoding := BytesEncodingBase64

	// Convert bytes to string based on encoding
	var data string
	switch encoding {
	case BytesEncodingBase16, BytesEncodingHex:
		data = fmt.Sprintf("%x", bytes)
	case BytesEncodingBase58:
		data = base58.Encode(bytes)
	case BytesEncodingBase64:
		data = base64.StdEncoding.EncodeToString(bytes)
	case BytesEncodingUtf8:
		data = string(bytes)
	default:
		// Default to base64 for unknown encodings
		data = base64.StdEncoding.EncodeToString(bytes)
	}

	return &BytesValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindBytesValue},
			},
			valueType: bytesType,
		},
		Data:     data,
		Encoding: encoding,
	}
}

func (b *BytesValueNode) GetValue() interface{} {
	// Convert the string data back to bytes based on encoding
	switch b.Encoding {
	case BytesEncodingBase16, BytesEncodingHex:
		if bytes, err := hex.DecodeString(b.Data); err == nil {
			return bytes
		}
		return []byte(b.Data)
	case BytesEncodingBase58:
		if bytes, err := base58.Decode(b.Data); err == nil {
			return bytes
		}
		return []byte(b.Data)
	case BytesEncodingBase64:
		if bytes, err := base64.StdEncoding.DecodeString(b.Data); err == nil {
			return bytes
		}
		return []byte(b.Data)
	case BytesEncodingUtf8:
		return []byte(b.Data)
	default:
		// Try to decode as base64 by default
		if bytes, err := base64.StdEncoding.DecodeString(b.Data); err == nil {
			return bytes
		}
		return []byte(b.Data)
	}
}

func (b *BytesValueNode) Clone() Node {
	return NewBytesValueNode(b.Encoding, b.Data)
}

func (b *BytesValueNode) Validate() error {
	if err := b.BaseValueNode.Validate(); err != nil {
		return err
	}

	if b.valueType == nil {
		return fmt.Errorf("bytes value must have a type")
	}

	_, ok := b.valueType.(*BytesTypeNode)
	if !ok {
		return fmt.Errorf("bytes value type must be BytesTypeNode")
	}

	// Validate encoding is supported
	switch b.Encoding {
	case BytesEncodingBase16, BytesEncodingBase58, BytesEncodingBase64, BytesEncodingBase64URL, BytesEncodingHex, BytesEncodingUtf8, BytesEncodingRaw:
		// Valid encoding
	default:
		return fmt.Errorf("unsupported encoding: %s", b.Encoding)
	}

	return nil
}

// Children returns the child nodes of the BytesValueNode
func (b *BytesValueNode) Children() []Node {
	return []Node{}
}

// SetValueType sets the value type for the BytesValueNode
func (b *BytesValueNode) SetValueType(valueType TypeNode) {
	b.valueType = valueType
}

func (b *BytesValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(b.kind),
		"data":     b.Data,
		"encoding": string(b.Encoding),
	}
	return json.Marshal(data)
}

// PublicKeyValueNode represents public key values
type PublicKeyValueNode struct {
	BaseValueNode
	PublicKey  string `json:"publicKey"`
	Identifier string `json:"identifier,omitempty"`
}

func NewPublicKeyValueNode(publicKey string, publicKeyType *PublicKeyTypeNode) *PublicKeyValueNode {
	return &PublicKeyValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPublicKeyValue},
			},
			valueType: publicKeyType,
		},
		PublicKey:  publicKey,
		Identifier: "",
	}
}

// NewPublicKeyValueNodeWithIdentifier creates a new PublicKeyValueNode with an identifier
func NewPublicKeyValueNodeWithIdentifier(publicKey string, identifier string, publicKeyType *PublicKeyTypeNode) *PublicKeyValueNode {
	// Convert identifier to camelCase
	camelCaseIdentifier := ToCamelCase(identifier)

	return &PublicKeyValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindPublicKeyValue},
			},
			valueType: publicKeyType,
		},
		PublicKey:  publicKey,
		Identifier: camelCaseIdentifier,
	}
}

func (p *PublicKeyValueNode) GetValue() interface{} {
	return p.PublicKey
}

func (p *PublicKeyValueNode) Clone() Node {
	// If identifier is not empty, use the constructor with identifier
	if p.Identifier != "" {
		return NewPublicKeyValueNodeWithIdentifier(p.PublicKey, p.Identifier, p.valueType.(*PublicKeyTypeNode))
	}
	return NewPublicKeyValueNode(p.PublicKey, p.valueType.(*PublicKeyTypeNode))
}

func (p *PublicKeyValueNode) Validate() error {
	if err := p.BaseValueNode.Validate(); err != nil {
		return err
	}

	if p.valueType == nil {
		return fmt.Errorf("public key value must have a type")
	}

	_, ok := p.valueType.(*PublicKeyTypeNode)
	if !ok {
		return fmt.Errorf("public key value type must be PublicKeyTypeNode")
	}

	// Basic validation - Solana public keys are base58 encoded and should be 44 characters
	if len(p.PublicKey) < 32 || len(p.PublicKey) > 44 {
		return fmt.Errorf("invalid public key format")
	}

	return nil
}

// Children returns the child nodes of the PublicKeyValueNode
func (p *PublicKeyValueNode) Children() []Node {
	return []Node{}
}

func (p *PublicKeyValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":      string(p.kind),
		"publicKey": p.PublicKey,
	}

	// Only include identifier if it's not empty
	if p.Identifier != "" {
		data["identifier"] = p.Identifier
	}

	return json.Marshal(data)
}

// StructFieldValueNode represents a field value in a struct
type StructFieldValueNode struct {
	BaseValueNode
	Name  string    `json:"name"`
	Value ValueNode `json:"value"`
}

func NewStructFieldValueNode(name string, value ValueNode) *StructFieldValueNode {
	return &StructFieldValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStructFieldValue},
			},
			valueType: value.GetValueType(),
		},
		Name:  name,
		Value: value,
	}
}

func (s *StructFieldValueNode) GetValue() interface{} {
	return s.Value.GetValue()
}

func (s *StructFieldValueNode) Clone() Node {
	return NewStructFieldValueNode(s.Name, s.Value.Clone().(ValueNode))
}

func (s *StructFieldValueNode) Validate() error {
	if err := s.BaseValueNode.Validate(); err != nil {
		return err
	}

	if s.Name == "" {
		return fmt.Errorf("struct field name cannot be empty")
	}

	if s.Value == nil {
		return fmt.Errorf("struct field value cannot be nil")
	}

	if err := s.Value.Validate(); err != nil {
		return fmt.Errorf("invalid field value: %w", err)
	}

	return nil
}

func (s *StructFieldValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(s.kind),
		"name":  s.Name,
		"value": s.Value,
	}
	return json.Marshal(data)
}

// StructValueNode represents struct values with generic field constraints
type StructValueNode struct {
	BaseValueNode
	Fields []StructFieldValueNode `json:"fields"`
}

func NewStructValueNode(structType TypeNode, fields ...StructFieldValueNode) *StructValueNode {
	return &StructValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindStructValue},
			},
			valueType: structType,
		},
		Fields: fields,
	}
}

func (s *StructValueNode) GetValue() interface{} {
	fieldMap := make(map[string]interface{})
	for _, field := range s.Fields {
		fieldMap[field.Name] = field.GetValue()
	}
	return fieldMap
}

func (s *StructValueNode) Clone() Node {
	clonedFields := make([]StructFieldValueNode, len(s.Fields))
	for i, field := range s.Fields {
		clonedFields[i] = *field.Clone().(*StructFieldValueNode)
	}
	return NewStructValueNode(s.valueType, clonedFields...)
}

func (s *StructValueNode) Validate() error {
	if err := s.BaseValueNode.Validate(); err != nil {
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

func (s *StructValueNode) Children() []Node {
	children := make([]Node, len(s.Fields))
	for i, field := range s.Fields {
		children[i] = &field
	}
	return children
}

func (s *StructValueNode) AddField(field StructFieldValueNode) *StructValueNode {
	s.Fields = append(s.Fields, field)
	return s
}

func (s *StructValueNode) GetFieldByName(name string) *StructFieldValueNode {
	for i, field := range s.Fields {
		if field.Name == name {
			return &s.Fields[i]
		}
	}
	return nil
}

func (s *StructValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(s.kind),
		"fields": s.Fields,
	}
	return json.Marshal(data)
}

// ArrayValueNode represents array values with generic element constraints
type ArrayValueNode struct {
	BaseValueNode
	Items []ValueNode `json:"items"`
}

func NewArrayValueNode(arrayType TypeNode, items ...ValueNode) *ArrayValueNode {
	return &ArrayValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindArrayValue},
			},
			valueType: arrayType,
		},
		Items: items,
	}
}

func (a *ArrayValueNode) GetValue() interface{} {
	values := make([]interface{}, len(a.Items))
	for i, item := range a.Items {
		values[i] = item.GetValue()
	}
	return values
}

func (a *ArrayValueNode) Clone() Node {
	clonedItems := make([]ValueNode, len(a.Items))
	for i, item := range a.Items {
		clonedItems[i] = item.Clone().(ValueNode)
	}
	return NewArrayValueNode(a.valueType, clonedItems...)
}

func (a *ArrayValueNode) Validate() error {
	if err := a.BaseValueNode.Validate(); err != nil {
		return err
	}

	for i, item := range a.Items {
		if item == nil {
			return fmt.Errorf("array item at index %d cannot be nil", i)
		}

		if err := item.Validate(); err != nil {
			return fmt.Errorf("invalid array item at index %d: %w", i, err)
		}
	}

	return nil
}

func (a *ArrayValueNode) Children() []Node {
	children := make([]Node, len(a.Items))
	for i, item := range a.Items {
		children[i] = item
	}
	return children
}

func (a *ArrayValueNode) AddItem(item ValueNode) *ArrayValueNode {
	a.Items = append(a.Items, item)
	return a
}

func (a *ArrayValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(a.kind),
		"items": a.Items,
	}
	return json.Marshal(data)
}

// NoneValueNode represents a None value for optional types
type NoneValueNode struct {
	BaseValueNode
}

func NewNoneValueNode(optionType TypeNode) *NoneValueNode {
	return &NoneValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindNoneValue},
			},
			valueType: optionType,
		},
	}
}

func (n *NoneValueNode) GetValue() interface{} {
	return nil
}

func (n *NoneValueNode) Clone() Node {
	return NewNoneValueNode(n.valueType)
}

func (n *NoneValueNode) Validate() error {
	if err := n.BaseValueNode.Validate(); err != nil {
		return err
	}

	if n.valueType == nil {
		return fmt.Errorf("none value must have a type")
	}

	return nil
}

func (n *NoneValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(n.kind),
	}
	return json.Marshal(data)
}

// SomeValueNode represents a Some value for optional types
type SomeValueNode struct {
	BaseValueNode
	Value ValueNode `json:"value"`
}

func NewSomeValueNode(value ValueNode, optionType TypeNode) *SomeValueNode {
	return &SomeValueNode{
		BaseValueNode: BaseValueNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindSomeValue},
			},
			valueType: optionType,
		},
		Value: value,
	}
}

func (s *SomeValueNode) GetValue() interface{} {
	return s.Value.GetValue()
}

func (s *SomeValueNode) Clone() Node {
	return NewSomeValueNode(s.Value.Clone().(ValueNode), s.valueType)
}

func (s *SomeValueNode) Validate() error {
	if err := s.BaseValueNode.Validate(); err != nil {
		return err
	}

	if s.Value == nil {
		return fmt.Errorf("some value cannot be nil")
	}

	if err := s.Value.Validate(); err != nil {
		return fmt.Errorf("invalid some value: %w", err)
	}

	return nil
}

func (s *SomeValueNode) Children() []Node {
	return []Node{s.Value}
}

func (s *SomeValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":  string(s.kind),
		"value": s.Value,
	}
	return json.Marshal(data)
}
