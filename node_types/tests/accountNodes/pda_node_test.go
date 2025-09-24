package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestPdaNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewConcretePdaNode("test")
		assert.Equal(t, nodes.NodeKindPda, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewConcretePdaNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewConcretePdaNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
