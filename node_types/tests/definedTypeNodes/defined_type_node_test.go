package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestDefinedTypeNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.DefinedType("test", nodes.U32())
		assert.Equal(t, nodes.NodeKindDefinedType, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.DefinedType("test", nodes.U32())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.DefinedType("test", nodes.U32())
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
