package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestEnumEmptyVariantTypeNodeBuilder(t *testing.T) {
	t.Run("it can build an enum empty variant type node", func(t *testing.T) {
		builder := nodes.NewEnumEmptyVariantTypeNodeBuilder()
		variant, err := builder.WithName("test").Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
	})

	t.Run("it can build an enum empty variant type node with discriminator", func(t *testing.T) {
		builder := nodes.NewEnumEmptyVariantTypeNodeBuilder()
		discriminator := 42
		variant, err := builder.WithName("test").WithDiscriminator(discriminator).Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
		assert.Equal(t, &discriminator, variant.GetDiscriminator())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		builder := nodes.NewEnumEmptyVariantTypeNodeBuilder()
		variant, err := builder.Build()
		assert.Error(t, err)
		assert.Nil(t, variant)
		assert.Contains(t, err.Error(), "enum variant name cannot be empty")
	})
}

func TestEnumStructVariantTypeNodeBuilder(t *testing.T) {
	t.Run("it can build an enum struct variant type node", func(t *testing.T) {
		builder := nodes.NewEnumStructVariantTypeNodeBuilder()
		structType := nodes.NewStructTypeNode()
		variant, err := builder.WithName("test").WithStruct(structType).Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
		assert.Equal(t, structType, variant.Struct)
	})

	t.Run("it can build an enum struct variant type node with discriminator", func(t *testing.T) {
		builder := nodes.NewEnumStructVariantTypeNodeBuilder()
		structType := nodes.NewStructTypeNode()
		discriminator := 42
		variant, err := builder.WithName("test").WithStruct(structType).WithDiscriminator(discriminator).Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
		assert.Equal(t, &discriminator, variant.GetDiscriminator())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		builder := nodes.NewEnumStructVariantTypeNodeBuilder()
		structType := nodes.NewStructTypeNode()
		variant, err := builder.WithStruct(structType).Build()
		assert.Error(t, err)
		assert.Nil(t, variant)
		assert.Contains(t, err.Error(), "enum variant name cannot be empty")
	})

	t.Run("it returns error when struct type is nil", func(t *testing.T) {
		builder := nodes.NewEnumStructVariantTypeNodeBuilder()
		variant, err := builder.WithName("test").Build()
		assert.Error(t, err)
		assert.Nil(t, variant)
		assert.Contains(t, err.Error(), "enum struct variant must have a struct type")
	})
}

func TestEnumTupleVariantTypeNodeBuilder(t *testing.T) {
	t.Run("it can build an enum tuple variant type node", func(t *testing.T) {
		builder := nodes.NewEnumTupleVariantTypeNodeBuilder()
		tupleType := nodes.NewTupleTypeNode()
		variant, err := builder.WithName("test").WithTuple(tupleType).Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
		assert.Equal(t, tupleType, variant.Tuple)
	})

	t.Run("it can build an enum tuple variant type node with discriminator", func(t *testing.T) {
		builder := nodes.NewEnumTupleVariantTypeNodeBuilder()
		tupleType := nodes.NewTupleTypeNode()
		discriminator := 42
		variant, err := builder.WithName("test").WithTuple(tupleType).WithDiscriminator(discriminator).Build()
		assert.NoError(t, err)
		assert.NotNil(t, variant)
		assert.Equal(t, "test", variant.GetName())
		assert.Equal(t, &discriminator, variant.GetDiscriminator())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		builder := nodes.NewEnumTupleVariantTypeNodeBuilder()
		tupleType := nodes.NewTupleTypeNode()
		variant, err := builder.WithTuple(tupleType).Build()
		assert.Error(t, err)
		assert.Nil(t, variant)
		assert.Contains(t, err.Error(), "enum variant name cannot be empty")
	})

	t.Run("it returns error when tuple type is nil", func(t *testing.T) {
		builder := nodes.NewEnumTupleVariantTypeNodeBuilder()
		variant, err := builder.WithName("test").Build()
		assert.Error(t, err)
		assert.Nil(t, variant)
		assert.Contains(t, err.Error(), "enum tuple variant must have a tuple type")
	})
}