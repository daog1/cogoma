package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestEnumValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"testVariant",
			nodes.NumberValue(42, nodes.U32()),
		)
		assert.Equal(t, nodes.NodeKind("enumValueNode"), node.Kind())
	})

	t.Run("it converts variant name to camelCase", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test_variant",
			nodes.NumberValue(42, nodes.U32()),
		)
		assert.Equal(t, "testVariant", node.Variant)
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test",
			nodes.NumberValue(42, nodes.U32()),
		)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test",
			nodes.NumberValue(42, nodes.U32()),
		)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it has correct children", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test",
			nodes.NumberValue(42, nodes.U32()),
		)
		children := node.Children()
		assert.Len(t, children, 2)
	})

	t.Run("it handles nil value", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test",
			nil,
		)
		err := node.Validate()
		assert.NoError(t, err)
		children := node.Children()
		assert.Len(t, children, 1)
	})

	t.Run("it serializes to JSON correctly", func(t *testing.T) {
		node := nodes.NewEnumValueNode(
			nodes.NewDefinedTypeLinkNode("testEnum"),
			"test",
			nodes.NumberValue(42, nodes.U32()),
		)
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.Contains(t, string(jsonData), "\"kind\":\"enumValueNode\"")
		assert.Contains(t, string(jsonData), "\"variant\":\"test\"")
	})
}
