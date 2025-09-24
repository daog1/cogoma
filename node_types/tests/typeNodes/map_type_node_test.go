package typeNodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestMapTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewMapTypeNode(nodes.U8(), nodes.U32(), nodes.NewRemainderCountNode())
		assert.Equal(t, nodes.NodeKindMapType, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewMapTypeNode(nodes.U8(), nodes.U32(), nodes.NewRemainderCountNode())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewMapTypeNode(nodes.U8(), nodes.U32(), nodes.NewRemainderCountNode())
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
