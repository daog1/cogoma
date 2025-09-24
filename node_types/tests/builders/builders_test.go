package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestEnumTypeNodeBuilder(t *testing.T) {
	t.Run("it can build an enum type node", func(t *testing.T) {
		builder := nodes.NewEnumTypeNodeBuilder()
		variant := nodes.EnumEmpty("test")
		enum, err := builder.AddVariant(variant).Build()
		assert.NoError(t, err)
		assert.NotNil(t, enum)
		assert.Equal(t, nodes.NodeKindEnumType, enum.Kind())
		assert.Len(t, enum.GetVariants(), 1)
	})

	t.Run("it can build an enum type node with size", func(t *testing.T) {
		builder := nodes.NewEnumTypeNodeBuilder()
		variant := nodes.EnumEmpty("test")
		size := nodes.U8()
		enum, err := builder.AddVariant(variant).WithSize(*size).Build()
		assert.NoError(t, err)
		assert.NotNil(t, enum)
		assert.Equal(t, nodes.NodeKindEnumType, enum.Kind())
		assert.Equal(t, nodes.NumberFormatU8, enum.GetSize().Format)
	})

	t.Run("it can build an enum type node with struct variant", func(t *testing.T) {
		builder := nodes.NewEnumTypeNodeBuilder()
		structField := nodes.Field("field", nodes.U32())
		structType := nodes.Struct(structField)
		variant := nodes.NewEnumStructVariantTypeNode("test", structType)
		enum, err := builder.AddVariant(variant).Build()
		assert.NoError(t, err)
		assert.NotNil(t, enum)
		assert.Equal(t, nodes.NodeKindEnumType, enum.Kind())
		assert.Len(t, enum.GetVariants(), 1)
	})

	t.Run("it can build an enum type node with tuple variant", func(t *testing.T) {
		builder := nodes.NewEnumTypeNodeBuilder()
		tupleType := nodes.NewTupleTypeNode(nodes.U32(), nodes.U64())
		variant := nodes.NewEnumTupleVariantTypeNode("test", tupleType)
		enum, err := builder.AddVariant(variant).Build()
		assert.NoError(t, err)
		assert.NotNil(t, enum)
		assert.Equal(t, nodes.NodeKindEnumType, enum.Kind())
		assert.Len(t, enum.GetVariants(), 1)
	})
}
func TestMapTypeNodeBuilder(t *testing.T) {
	t.Run("it can build a map type node", func(t *testing.T) {
		builder := nodes.NewMapTypeNodeBuilder()
		mapType, err := builder.WithKey(nodes.U8()).WithValue(nodes.U32()).Build()
		assert.NoError(t, err)
		assert.NotNil(t, mapType)
		assert.Equal(t, nodes.NodeKindMapType, mapType.Kind())
	})

	t.Run("it returns error when key type is nil", func(t *testing.T) {
		builder := nodes.NewMapTypeNodeBuilder()
		mapType, err := builder.WithValue(nodes.U32()).Build()
		assert.Error(t, err)
		assert.Nil(t, mapType)
		assert.Contains(t, err.Error(), "map key type cannot be nil")
	})
}

func TestSetTypeNodeBuilder(t *testing.T) {
	t.Run("it can build a set type node with default count", func(t *testing.T) {
		builder := nodes.NewSetTypeNodeBuilder()
		setType, err := builder.WithItem(nodes.U8()).Build()
		assert.NoError(t, err)
		assert.NotNil(t, setType)
		assert.Equal(t, nodes.NodeKindSetType, setType.Kind())
		assert.Equal(t, nodes.U8(), setType.GetItem())
		assert.NotNil(t, setType.GetCount())
	})

	t.Run("it can build a set type node with custom count", func(t *testing.T) {
		builder := nodes.NewSetTypeNodeBuilder()
		count := nodes.NewFixedCountNode(5)
		setType, err := builder.WithItem(nodes.U8()).WithCount(count).Build()
		assert.NoError(t, err)
		assert.NotNil(t, setType)
		assert.Equal(t, nodes.NodeKindSetType, setType.Kind())
		assert.Equal(t, nodes.U8(), setType.GetItem())
		assert.Equal(t, count, setType.GetCount())
	})

	t.Run("it returns error when item type is nil", func(t *testing.T) {
		builder := nodes.NewSetTypeNodeBuilder()
		setType, err := builder.Build()
		assert.Error(t, err)
		assert.Nil(t, setType)
		assert.Contains(t, err.Error(), "set item type cannot be nil")
	})
}

func TestTupleTypeNodeBuilder(t *testing.T) {
	t.Run("it can build a tuple type node", func(t *testing.T) {
		builder := nodes.NewTupleTypeNodeBuilder()
		tuple := builder.AddItem(nodes.U8()).AddItem(nodes.U32()).Build()
		assert.NotNil(t, tuple)
		assert.Equal(t, nodes.NodeKindTupleType, tuple.Kind())
		assert.Len(t, tuple.Items, 2)
	})
}

func TestPreOffsetTypeNodeBuilder(t *testing.T) {
	t.Run("it can build a pre-offset type node", func(t *testing.T) {
		builder := nodes.NewPreOffsetTypeNodeBuilder()
		inner := nodes.U32()
		preOffset, err := builder.WithOffset(42).WithType(inner).Build()
		assert.NoError(t, err)
		assert.NotNil(t, preOffset)
		assert.Equal(t, nodes.NodeKindPreOffsetType, preOffset.Kind())
	})

	t.Run("it returns error when type is nil", func(t *testing.T) {
		builder := nodes.NewPreOffsetTypeNodeBuilder()
		preOffset, err := builder.WithOffset(42).Build()
		assert.Error(t, err)
		assert.Nil(t, preOffset)
		assert.Contains(t, err.Error(), "pre-offset type cannot be nil")
	})
}

func TestConstantValueNodeBuilder(t *testing.T) {
	t.Run("it can build a constant value node", func(t *testing.T) {
		builder := nodes.NewConstantValueNodeBuilder()
		valueType := nodes.U32()
		value := nodes.NewNumberValueNode(42, valueType)
		constant, err := builder.WithType(valueType).WithValue(value).Build()
		assert.NoError(t, err)
		assert.NotNil(t, constant)
		assert.Equal(t, nodes.NodeKindConstantValue, constant.Kind())
	})

	t.Run("it returns error when type is nil", func(t *testing.T) {
		builder := nodes.NewConstantValueNodeBuilder()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		constant, err := builder.WithValue(value).Build()
		assert.Error(t, err)
		assert.Nil(t, constant)
		assert.Contains(t, err.Error(), "constant value type cannot be nil")
	})
}

func TestEnumValueNodeBuilder(t *testing.T) {
	/*t.Run("it can build an enum value node", func(t *testing.T) {
	builder := nodes.NewEnumValueNodeBuilder()
	enumType := nodes.NewEnumTypeNode()
	value := nodes.NewNumberValueNode(42, nodes.U32())
	enumValue, err := builder.WithType(enumType).WithVariant("test").WithValue(value).Build()
	assert.NoError(t, err)
	assert.NotNil(t, enumValue)
	assert.Equal(t, nodes.NodeKind("enumValueNode"), enumValue.Kind())
	})*/

	t.Run("it returns error when type is nil", func(t *testing.T) {
		builder := nodes.NewEnumValueNodeBuilder()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		enumValue, err := builder.WithVariant("test").WithValue(value).Build()
		assert.Error(t, err)
		assert.Nil(t, enumValue)
		assert.Contains(t, err.Error(), "enum link cannot be nil")
	})
}

func TestMapValueNodeBuilder(t *testing.T) {
	t.Run("it can build a map value node", func(t *testing.T) {
		builder := nodes.NewMapValueNodeBuilder()
		mapType := nodes.NewMapTypeNodeWithRemainderCount(nodes.U8(), nodes.U32())
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		mapValue, err := builder.WithType(mapType).AddEntry(key, value).Build()
		assert.NoError(t, err)
		assert.NotNil(t, mapValue)
		assert.Equal(t, nodes.NodeKind("mapValueNode"), mapValue.Kind())
	})

	t.Run("it returns error when type is nil", func(t *testing.T) {
		builder := nodes.NewMapValueNodeBuilder()
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		mapValue, err := builder.AddEntry(key, value).Build()
		assert.Error(t, err)
		assert.Nil(t, mapValue)
		assert.Contains(t, err.Error(), "map type cannot be nil")
	})
}

func TestSetValueNodeBuilder(t *testing.T) {
	t.Run("it can build a set value node", func(t *testing.T) {
		builder := nodes.NewSetValueNodeBuilder()
		setType := nodes.NewSetTypeNodeWithRemainderCount(nodes.U8())
		item := nodes.U8Val(42)
		setValue, err := builder.WithType(setType).AddItem(item).Build()
		assert.NoError(t, err)
		assert.NotNil(t, setValue)
		assert.Equal(t, nodes.NodeKind("setValueNode"), setValue.Kind())
	})

	t.Run("it returns error when type is nil", func(t *testing.T) {
		builder := nodes.NewSetValueNodeBuilder()
		item := nodes.U8Val(42)
		setValue, err := builder.AddItem(item).Build()
		assert.Error(t, err)
		assert.Nil(t, setValue)
		assert.Contains(t, err.Error(), "set type cannot be nil")
	})
}

func TestConvenienceFunctions(t *testing.T) {
	t.Run("ConstBytes creates constant bytes value", func(t *testing.T) {
		data := []byte{1, 2, 3}
		constant := nodes.ConstBytes(data)
		assert.NotNil(t, constant)
		assert.Equal(t, nodes.NodeKindConstantValue, constant.Kind())
	})

	t.Run("ConstDisc creates constant discriminator value", func(t *testing.T) {
		disc := []byte{0x12, 0x34}
		constant := nodes.ConstDisc(disc)
		assert.NotNil(t, constant)
		assert.Equal(t, nodes.NodeKindConstantValue, constant.Kind())
	})

	t.Run("FieldDisc creates field with discriminator default", func(t *testing.T) {
		field := nodes.FieldDisc("discriminator", []byte{0xAB, 0xCD})
		assert.NotNil(t, field)
		assert.Equal(t, "discriminator", field.Name)
	})

	t.Run("Account creates account node", func(t *testing.T) {
		account := nodes.Account("TestAccount", nodes.U32())
		assert.NotNil(t, account)
		assert.Equal(t, "TestAccount", account.GetName())
	})

	t.Run("Instruction creates instruction node", func(t *testing.T) {
		instruction := nodes.Instruction("TestInstruction")
		assert.NotNil(t, instruction)
		assert.Equal(t, "TestInstruction", instruction.GetName())
	})

	t.Run("EnumEmpty creates empty enum variant", func(t *testing.T) {
		variant := nodes.EnumEmpty("EmptyVariant")
		assert.NotNil(t, variant)
		assert.Equal(t, "emptyVariant", variant.GetName())
	})

	t.Run("Enum creates enum type", func(t *testing.T) {
		variant := nodes.EnumEmpty("Variant")
		enum := nodes.Enum(variant)
		assert.NotNil(t, enum)
		assert.Len(t, enum.GetVariants(), 1)
	})

	t.Run("DefinedType creates defined type node", func(t *testing.T) {
		definedType := nodes.DefinedType("MyType", nodes.U64())
		assert.NotNil(t, definedType)
		assert.Equal(t, "MyType", definedType.GetName())
	})
}
