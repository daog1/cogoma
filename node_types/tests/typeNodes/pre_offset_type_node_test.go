package typeNodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestPreOffsetTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42)
		assert.Equal(t, nodes.NodeKindPreOffsetType, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it supports strategy parameter", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42, "absolute")
		assert.Equal(t, "absolute", node.GetStrategy())
	})

	t.Run("it has correct offset", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42)
		assert.Equal(t, 42, node.GetOffset())
	})

	t.Run("it has correct type", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42)
		assert.Equal(t, inner, node.GetType())
	})

	t.Run("it validates strategy", func(t *testing.T) {
		inner := nodes.U32()
		node := nodes.NewPreOffsetTypeNode(inner, 42, "invalid")
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid pre-offset strategy")
	})
}
