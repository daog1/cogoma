package typeNodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestSetTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewRemainderCountNode())
		assert.Equal(t, nodes.NodeKindSetType, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewRemainderCountNode())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewRemainderCountNode())
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it has correct item and count", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewRemainderCountNode())
		assert.Equal(t, nodes.U8(), node.GetItem())
		assert.Equal(t, nodes.NewRemainderCountNode(), node.GetCount())
	})

	t.Run("it calculates size correctly with fixed count", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewFixedCountNode(5))

		typeInfo := node.GetTypeInfo()
		assert.True(t, typeInfo.IsSized)
		assert.Equal(t, 5, *typeInfo.Size) // 1 * 5 = 5
	})

	t.Run("it handles nil count correctly", func(t *testing.T) {
		node := nodes.NewSetTypeNode(nodes.U8(), nodes.NewRemainderCountNode())

		// Test validation with nil count
		node.Count = nil
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "set count cannot be nil")
	})

	t.Run("it supports backward compatibility", func(t *testing.T) {
		node := nodes.NewSetTypeNodeWithRemainderCount(nodes.U8())

		assert.Equal(t, nodes.NodeKindSetType, node.Kind())
		assert.Equal(t, nodes.U8(), node.GetItem())
		assert.NotNil(t, node.GetCount())
		assert.Equal(t, nodes.NodeKindRemainderCountNode, node.GetCount().Kind())
	})
}
