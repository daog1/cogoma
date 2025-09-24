package node_types

import (
	"fmt"
)

// TypeNodeBuilder provides a fluent API for building type nodes
type TypeNodeBuilder struct {
	nodeType NodeKind
	data     map[string]interface{}
}

func NewTypeNodeBuilder() *TypeNodeBuilder {
	return &TypeNodeBuilder{
		data: make(map[string]interface{}),
	}
}

func (b *TypeNodeBuilder) NumberType(format NumberFormat, endian Endianness) *TypeNodeBuilder {
	b.nodeType = NodeKindNumberType
	b.data["format"] = format
	b.data["endian"] = endian
	return b
}

func (b *TypeNodeBuilder) StringType(encoding BytesEncoding) *TypeNodeBuilder {
	b.nodeType = NodeKindStringType
	b.data["encoding"] = encoding
	return b
}

func (b *TypeNodeBuilder) BooleanType(size int) *TypeNodeBuilder {
	b.nodeType = NodeKindBooleanType
	b.data["size"] = size
	return b
}

func (b *TypeNodeBuilder) BytesType(encoding BytesEncoding) *TypeNodeBuilder {
	b.nodeType = NodeKindBytesType
	b.data["encoding"] = encoding
	return b
}

func (b *TypeNodeBuilder) PublicKeyType() *TypeNodeBuilder {
	b.nodeType = NodeKindPublicKeyType
	return b
}

func (b *TypeNodeBuilder) Build() (TypeNode, error) {
	switch b.nodeType {
	case NodeKindNumberType:
		format, ok1 := b.data["format"].(NumberFormat)
		endian, ok2 := b.data["endian"].(Endianness)
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("invalid number type data")
		}
		return NewNumberTypeNode(format, endian), nil

	case NodeKindStringType:
		encoding, ok := b.data["encoding"].(BytesEncoding)
		if !ok {
			return nil, fmt.Errorf("invalid string type data")
		}
		return NewStringTypeNode(encoding), nil

	case NodeKindBooleanType:
		size, ok := b.data["size"].(int)
		if !ok {
			return nil, fmt.Errorf("invalid boolean type data")
		}
		return NewBooleanTypeNode(size), nil

	case NodeKindBytesType:
		return NewBytesTypeNode(), nil
	case NodeKindPublicKeyType:
		return NewPublicKeyTypeNode(), nil

	default:
		return nil, fmt.Errorf("unsupported type node kind: %s", b.nodeType)
	}
}

// ValueNodeBuilder provides a fluent API for building value nodes
type ValueNodeBuilder struct {
	nodeType  NodeKind
	data      map[string]interface{}
	valueType TypeNode
}

func NewValueNodeBuilder() *ValueNodeBuilder {
	return &ValueNodeBuilder{
		data: make(map[string]interface{}),
	}
}

func (b *ValueNodeBuilder) NumberValue(number float64, numberType *NumberTypeNode) *ValueNodeBuilder {
	b.nodeType = NodeKindNumberValue
	b.data["number"] = number
	b.valueType = numberType
	return b
}

func (b *ValueNodeBuilder) StringValue(str string, stringType *StringTypeNode) *ValueNodeBuilder {
	b.nodeType = NodeKindStringValue
	b.data["string"] = str
	b.valueType = stringType
	return b
}

func (b *ValueNodeBuilder) BooleanValue(boolean bool, booleanType *BooleanTypeNode) *ValueNodeBuilder {
	b.nodeType = NodeKindBooleanValue
	b.data["boolean"] = boolean
	b.valueType = booleanType
	return b
}

func (b *ValueNodeBuilder) BytesValue(bytes []byte, bytesType *BytesTypeNode) *ValueNodeBuilder {
	b.nodeType = NodeKindBytesValue
	b.data["bytes"] = bytes
	b.valueType = bytesType
	return b
}

func (b *ValueNodeBuilder) PublicKeyValue(publicKey string, publicKeyType *PublicKeyTypeNode) *ValueNodeBuilder {
	b.nodeType = NodeKindPublicKeyValue
	b.data["publicKey"] = publicKey
	b.valueType = publicKeyType
	return b
}

func (b *ValueNodeBuilder) Build() (ValueNode, error) {
	switch b.nodeType {
	case NodeKindNumberValue:
		number, ok := b.data["number"].(float64)
		if !ok {
			return nil, fmt.Errorf("invalid number value data")
		}
		numberType, ok := b.valueType.(*NumberTypeNode)
		if !ok {
			return nil, fmt.Errorf("invalid number type")
		}
		return NewNumberValueNode(number, numberType), nil

	case NodeKindStringValue:
		str, ok := b.data["string"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid string value data")
		}
		stringType, ok := b.valueType.(*StringTypeNode)
		if !ok {
			return nil, fmt.Errorf("invalid string type")
		}
		return NewStringValueNode(str, stringType), nil

	case NodeKindBooleanValue:
		boolean, ok := b.data["boolean"].(bool)
		if !ok {
			return nil, fmt.Errorf("invalid boolean value data")
		}
		booleanType, ok := b.valueType.(*BooleanTypeNode)
		if !ok {
			return nil, fmt.Errorf("invalid boolean type")
		}
		return NewBooleanValueNode(boolean, booleanType), nil

	case NodeKindBytesValue:
		bytes, ok := b.data["bytes"].([]byte)
		if !ok {
			// Try to get data and encoding from JSON
			data, dataOk := b.data["data"].(string)
			encodingStr, encodingOk := b.data["encoding"].(string)
			if dataOk && encodingOk {
				encoding := BytesEncoding(encodingStr)
				return NewBytesValueNode(encoding, data), nil
			}
			return nil, fmt.Errorf("invalid bytes value data")
		}
		bytesType, ok := b.valueType.(*BytesTypeNode)
		if !ok {
			return nil, fmt.Errorf("invalid bytes type")
		}
		return NewBytesValueNodeFromBytes(bytes, bytesType), nil

	case NodeKindPublicKeyValue:
		publicKey, ok := b.data["publicKey"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid public key value data")
		}
		publicKeyType, ok := b.valueType.(*PublicKeyTypeNode)
		if !ok {
			return nil, fmt.Errorf("invalid public key type")
		}
		return NewPublicKeyValueNode(publicKey, publicKeyType), nil

	default:
		return nil, fmt.Errorf("unsupported value node kind: %s", b.nodeType)
	}
}
