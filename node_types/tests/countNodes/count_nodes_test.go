package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestPrefixedCountNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		prefix := nodes.U32()
		node := nodes.NewPrefixedCountNode(*prefix)
		assert.Equal(t, nodes.NodeKindPrefixedCountNode, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		prefix := nodes.U32()
		node := nodes.NewPrefixedCountNode(*prefix)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		prefix := nodes.U32()
		node := nodes.NewPrefixedCountNode(*prefix)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it correctly identifies as not fixed size", func(t *testing.T) {
		prefix := nodes.U32()
		node := nodes.NewPrefixedCountNode(*prefix)
		assert.False(t, node.IsFixedSize())
	})

	t.Run("it correctly returns nil for fixed size", func(t *testing.T) {
		prefix := nodes.U32()
		node := nodes.NewPrefixedCountNode(*prefix)
		assert.Nil(t, node.GetFixedSize())
	})
}

func TestRemainderCountNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewRemainderCountNode()
		assert.Equal(t, nodes.NodeKindRemainderCountNode, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewRemainderCountNode()
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewRemainderCountNode()
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it correctly identifies as not fixed size", func(t *testing.T) {
		node := nodes.NewRemainderCountNode()
		assert.False(t, node.IsFixedSize())
	})

	t.Run("it correctly returns nil for fixed size", func(t *testing.T) {
		node := nodes.NewRemainderCountNode()
		assert.Nil(t, node.GetFixedSize())
	})
}
