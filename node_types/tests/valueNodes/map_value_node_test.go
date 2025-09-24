package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestMapValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		mapType := nodes.Map(nodes.U8(), nodes.U32())
		entry := nodes.MapEntry(nodes.U8Val(1), nodes.U32Val(42))
		node := nodes.NewMapValueNode(mapType, *entry)
		assert.Equal(t, nodes.NodeKind("mapValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		mapType := nodes.Map(nodes.U8(), nodes.U32())
		entry := nodes.MapEntry(nodes.U8Val(1), nodes.U32Val(42))
		node := nodes.NewMapValueNode(mapType, *entry)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		mapType := nodes.Map(nodes.U8(), nodes.U32())
		entry := nodes.MapEntry(nodes.U8Val(1), nodes.U32Val(42))
		node := nodes.NewMapValueNode(mapType, *entry)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it can add entries", func(t *testing.T) {
		mapType := nodes.Map(nodes.U8(), nodes.U32())
		node := nodes.NewMapValueNode(mapType)

		entry := nodes.MapEntry(nodes.U8Val(1), nodes.U32Val(42))
		node.AddEntry(entry)

		assert.Equal(t, 1, len(node.Entries))
	})

	t.Run("it has correct entry kind", func(t *testing.T) {
		entry := nodes.MapEntry(nodes.U8Val(1), nodes.U32Val(42))
		assert.Equal(t, nodes.NodeKind("mapEntryValueNode"), entry.Kind())
	})
}
