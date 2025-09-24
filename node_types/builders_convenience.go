package node_types

// Convenience functions for common node types
func U8() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatU8, EndiannessLittleEndian)
}

func U16() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatU16, EndiannessLittleEndian)
}
func SU16() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatShortU16, EndiannessLittleEndian)
}

func U32() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatU32, EndiannessLittleEndian)
}

func U64() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatU64, EndiannessLittleEndian)
}

func U128() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatU128, EndiannessLittleEndian)
}
func I8() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatI8, EndiannessLittleEndian)
}

func I16() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatI16, EndiannessLittleEndian)
}

func I32() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatI32, EndiannessLittleEndian)
}

func I64() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatI64, EndiannessLittleEndian)
}
func I128() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatI128, EndiannessLittleEndian)
}

func F32() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatF32, EndiannessLittleEndian)
}

func F64() *NumberTypeNode {
	return NewNumberTypeNode(NumberFormatF64, EndiannessLittleEndian)
}

func Utf8String() *StringTypeNode {
	return NewStringTypeNode(BytesEncodingUtf8)
}

func Base58String() *StringTypeNode {
	return NewStringTypeNode(BytesEncodingBase58)
}

func Boolean() *BooleanTypeNode {
	return NewBooleanTypeNode(1)
}

func Bytes() *BytesTypeNode {
	return NewBytesTypeNode()
}

func PublicKey() *PublicKeyTypeNode {
	return NewPublicKeyTypeNode()
}

// Helper functions for creating values
func NumberValue(number float64, numberType *NumberTypeNode) *NumberValueNode {
	return NewNumberValueNode(number, numberType)
}

func StringValue(str string, stringType *StringTypeNode) *StringValueNode {
	return NewStringValueNode(str, stringType)
}

func BooleanValue(boolean bool, booleanType *BooleanTypeNode) *BooleanValueNode {
	return NewBooleanValueNode(boolean, booleanType)
}

func BytesValue(bytes []byte, bytesType *BytesTypeNode) *BytesValueNode {
	return NewBytesValueNodeFromBytes(bytes, bytesType)
}

func PublicKeyValue(publicKey string, publicKeyType *PublicKeyTypeNode) *PublicKeyValueNode {
	return NewPublicKeyValueNode(publicKey, publicKeyType)
}

// Convenience value constructors
func U8Val(v uint8) *NumberValueNode   { return NumberValue(float64(v), U8()) }
func U16Val(v uint16) *NumberValueNode { return NumberValue(float64(v), U16()) }
func U32Val(v uint32) *NumberValueNode { return NumberValue(float64(v), U32()) }
func U64Val(v uint64) *NumberValueNode { return NumberValue(float64(v), U64()) }

func BytesVal(data []byte) *BytesValueNode { return BytesValue(data, Bytes()) }
func StringVal(s string) *StringValueNode  { return StringValue(s, Utf8String()) }

// Helper functions for creating common field types
func U8Field(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, U8())
}

func U32Field(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, U32())
}

func U64Field(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, U64())
}

func StringField(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, Utf8String())
}

func PublicKeyField(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, PublicKey())
}

// General field constructor
func Field(name string, typ TypeNode) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, typ)
}

// Field with default value
func FieldWithDefault(name string, typ TypeNode, defaultValue ValueNode) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, typ).WithDefaultValue(defaultValue)
}

// Struct constructor
func Struct(fields ...*StructFieldTypeNode) *StructTypeNode {
	return NewStructTypeNode(fields...)
}

// Tuple constructor
func Tuple(items ...TypeNode) *TupleTypeNode {
	return NewTupleTypeNode(items...)
}

// Map constructor
func Map(keyType, valueType TypeNode) *MapTypeNode {
	return NewMapTypeNodeWithRemainderCount(keyType, valueType)
}

// Set constructor
func Set(itemType TypeNode) *SetTypeNode {
	return NewSetTypeNodeWithRemainderCount(itemType)
}

// MapEntry constructor
func MapEntry(key, value ValueNode) *MapEntryValueNode {
	return NewMapEntryValueNode(key, value)
}

// Convenience functions for creating size prefix type nodes
func SizePrefix(typ, prefix TypeNode) *SizePrefixTypeNode {
	return NewSizePrefixTypeNode(typ, prefix)
}

func SizePrefixWithPrefix(typ, prefix TypeNode) *SizePrefixTypeNode {
	return NewSizePrefixTypeNode(typ, prefix)
}

// HiddenPrefix constructor
func HiddenPrefix(typ TypeNode, prefixes ...ConstantValueNode) *HiddenPrefixTypeNode {
	return NewHiddenPrefixTypeNode(typ, prefixes...)
}

// PostOffset constructor
func PostOffset(typ TypeNode, offset int, strategy PostOffsetStrategy) *PostOffsetTypeNode {
	return NewPostOffsetTypeNode(typ, offset, strategy)
}

// PreOffset constructor
func PreOffset(typ TypeNode, offset int, strategy ...string) *PreOffsetTypeNode {
	if len(strategy) > 0 {
		return NewPreOffsetTypeNode(typ, offset, strategy[0])
	}
	return NewPreOffsetTypeNode(typ, offset)
}

func BooleanField(name string) *StructFieldTypeNode {
	return NewStructFieldTypeNode(name, Boolean())
}

// GetTypeByName returns a type node based on its name
func GetTypeByName(typeName string) (TypeNode, error) {
	switch typeName {
	case "u8", "U8":
		return U8(), nil
	case "u16", "U16":
		return U16(), nil
	case "u32", "U32":
		return U32(), nil
	case "u64", "U64":
		return U64(), nil
	case "i8", "I8":
		return I8(), nil
	case "i16", "I16":
		return I16(), nil
	case "i32", "I32":
		return I32(), nil
	case "i64", "I64":
		return I64(), nil
	case "f32", "F32":
		return F32(), nil
	case "f64", "F64":
		return F64(), nil
	case "string", "String", "utf8", "Utf8":
		return Utf8String(), nil
	case "bool", "Bool", "boolean", "Boolean":
		return Boolean(), nil
	case "bytes", "Bytes":
		return Bytes(), nil
	case "publicKey", "PublicKey":
		return PublicKey(), nil
	default:
		return NewDefinedTypeLinkNode(typeName), nil
	}
}

// Account and instruction constructors
func Account(name string, dataType TypeNode) *ConcreteAccountNode {
	return NewConcreteAccountNode(name, dataType)
}

func Instruction(name string) *ConcreteInstructionNode {
	return NewConcreteInstructionNode(name)
}

// Enum constructors
func EnumEmpty(name string) *EnumEmptyVariantTypeNode {
	return NewEnumEmptyVariantTypeNode(name)
}

func Enum(variants ...EnumVariantTypeNode) *EnumTypeNode {
	return NewEnumTypeNode(variants...)
}

// EnumStruct constructor
func EnumStruct(name string, fields ...*StructFieldTypeNode) *EnumStructVariantTypeNode {
	structType := Struct(fields...)
	return NewEnumStructVariantTypeNode(name, structType)
}

// EnumTuple constructor
func EnumTuple(name string, items ...TypeNode) *EnumTupleVariantTypeNode {
	tupleType := Tuple(items...)
	return NewEnumTupleVariantTypeNode(name, tupleType)
}

func DefinedType(name string, typ TypeNode) *ConcreteDefinedTypeNode {
	return NewConcreteDefinedTypeNode(name, typ)
}

// Constants and discriminators functions
func ConstBytes(data []byte) *ConstantValueNode {
	return NewConstantValueNode(Bytes(), BytesVal(data))
}

func ConstDisc(discriminator []byte) *ConstantValueNode {
	return NewConstantValueNode(Bytes(), BytesVal(discriminator))
}

func ConstU8(v uint8) *ConstantValueNode {
	return NewConstantValueNode(U8(), U8Val(v))
}

func ConstU32(v uint32) *ConstantValueNode {
	return NewConstantValueNode(U32(), U32Val(v))
}

func FieldDisc(name string, discriminator []byte) *StructFieldTypeNode {
	return FieldWithDefault(name, Bytes(), BytesVal(discriminator))
}

func GetBoolModifier(b bool) BoolModifier {
	if b {
		return BoolModifierTrue
	} else {
		return BoolModifierFalse
	}
}
