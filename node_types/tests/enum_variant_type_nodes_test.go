package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestEnumEmptyVariantTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.EnumEmpty("test")
		assert.Equal(t, nodes.NodeKindEnumEmptyVariantType, node.Kind())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		node := nodes.EnumEmpty("test_variant")
		assert.Equal(t, "testVariant", node.GetName())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.EnumEmpty("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.EnumEmpty("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(*nodes.EnumEmptyVariantTypeNode).GetName())
	})

	t.Run("it implements EnumVariantTypeNode interface", func(t *testing.T) {
		node := nodes.EnumEmpty("test")
		assert.True(t, node.IsEnumVariantTypeNode())
		assert.Equal(t, "test", node.GetName())
		assert.Nil(t, node.GetDiscriminator())
		assert.Nil(t, node.GetDocs())
	})

	t.Run("it can be created with discriminator", func(t *testing.T) {
		discriminator := 42
		node := nodes.NewEnumEmptyVariantTypeNodeWithDiscriminator("test", discriminator)
		assert.Equal(t, nodes.NodeKindEnumEmptyVariantType, node.Kind())
		assert.Equal(t, "test", node.GetName())
		assert.Equal(t, &discriminator, node.GetDiscriminator())
	})
}

func TestEnumStructVariantTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		structType := nodes.Struct()
		node := nodes.NewEnumStructVariantTypeNode("test", structType)
		assert.Equal(t, nodes.NodeKindEnumStructVariantType, node.Kind())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		structType := nodes.Struct()
		node := nodes.NewEnumStructVariantTypeNode("test_variant", structType)
		assert.Equal(t, "testVariant", node.GetName())
	})

	t.Run("it can be validated", func(t *testing.T) {
		structType := nodes.Struct(nodes.Field("field", nodes.U32()))
		node := nodes.NewEnumStructVariantTypeNode("test", structType)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		structType := nodes.Struct(nodes.Field("field", nodes.U32()))
		node := nodes.NewEnumStructVariantTypeNode("test", structType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(*nodes.EnumStructVariantTypeNode).GetName())
	})

	t.Run("it implements EnumVariantTypeNode interface", func(t *testing.T) {
		structType := nodes.Struct(nodes.Field("field", nodes.U32()))
		node := nodes.NewEnumStructVariantTypeNode("test", structType)
		assert.True(t, node.IsEnumVariantTypeNode())
		assert.Equal(t, "test", node.GetName())
		assert.Nil(t, node.GetDiscriminator())
		assert.Nil(t, node.GetDocs())
		assert.Len(t, node.Children(), 1)
	})

	t.Run("it can be created with discriminator", func(t *testing.T) {
		structType := nodes.Struct(nodes.Field("field", nodes.U32()))
		discriminator := 42
		node := nodes.NewEnumStructVariantTypeNodeWithDiscriminator("test", structType, discriminator)
		assert.Equal(t, nodes.NodeKindEnumStructVariantType, node.Kind())
		assert.Equal(t, "test", node.GetName())
		assert.Equal(t, &discriminator, node.GetDiscriminator())
	})
}

func TestEnumTupleVariantTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode()
		node := nodes.NewEnumTupleVariantTypeNode("test", tupleType)
		assert.Equal(t, nodes.NodeKindEnumTupleVariantType, node.Kind())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode()
		node := nodes.NewEnumTupleVariantTypeNode("test_variant", tupleType)
		assert.Equal(t, "testVariant", node.GetName())
	})

	t.Run("it can be validated", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode(nodes.U32(), nodes.U64())
		node := nodes.NewEnumTupleVariantTypeNode("test", tupleType)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode(nodes.U32(), nodes.U64())
		node := nodes.NewEnumTupleVariantTypeNode("test", tupleType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(*nodes.EnumTupleVariantTypeNode).GetName())
	})

	t.Run("it implements EnumVariantTypeNode interface", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode(nodes.U32(), nodes.U64())
		node := nodes.NewEnumTupleVariantTypeNode("test", tupleType)
		assert.True(t, node.IsEnumVariantTypeNode())
		assert.Equal(t, "test", node.GetName())
		assert.Nil(t, node.GetDiscriminator())
		assert.Nil(t, node.GetDocs())
		assert.Len(t, node.Children(), 1)
	})

	t.Run("it can be created with discriminator", func(t *testing.T) {
		tupleType := nodes.NewTupleTypeNode(nodes.U32(), nodes.U64())
		discriminator := 42
		node := nodes.NewEnumTupleVariantTypeNodeWithDiscriminator("test", tupleType, discriminator)
		assert.Equal(t, nodes.NodeKindEnumTupleVariantType, node.Kind())
		assert.Equal(t, "test", node.GetName())
		assert.Equal(t, &discriminator, node.GetDiscriminator())
	})
}
