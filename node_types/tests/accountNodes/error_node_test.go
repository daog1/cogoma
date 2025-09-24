package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestErrorNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewConcreteErrorNode("test", 100, "test error")
		assert.Equal(t, nodes.NodeKindError, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewConcreteErrorNode("test", 100, "test error")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewConcreteErrorNode("test", 100, "test error")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it validates error code is non-negative", func(t *testing.T) {
		node := nodes.NewConcreteErrorNode("test", -1, "test error")
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error code must be non-negative")
	})

	t.Run("it validates error message is not empty", func(t *testing.T) {
		node := nodes.NewConcreteErrorNode("test", 100, "")
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "error message cannot be empty")
	})
}
