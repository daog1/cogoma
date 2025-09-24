package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestConstantValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.ConstBytes([]byte{42})
		assert.Equal(t, nodes.NodeKindConstantValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.ConstBytes([]byte{42})
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.ConstBytes([]byte{42})
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
