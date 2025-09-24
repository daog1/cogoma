package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestMapEntryValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewMapEntryValueNode(key, value)
		assert.Equal(t, nodes.NodeKind("mapEntryValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewMapEntryValueNode(key, value)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewMapEntryValueNode(key, value)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it returns children", func(t *testing.T) {
		key := nodes.NewNumberValueNode(1, nodes.U8())
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewMapEntryValueNode(key, value)
		children := node.Children()
		assert.Equal(t, 2, len(children))
		assert.Equal(t, key, children[0])
		assert.Equal(t, value, children[1])
	})
}