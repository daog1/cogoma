package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestInstructionAccountNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewConcreteInstructionAccountNode("test")
		assert.Equal(t, nodes.NodeKindInstructionAccount, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewConcreteInstructionAccountNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewConcreteInstructionAccountNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestInstructionArgumentNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewConcreteInstructionArgumentNode("test", nodes.U32())
		assert.Equal(t, nodes.NodeKindInstructionArgument, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewConcreteInstructionArgumentNode("test", nodes.U32())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewConcreteInstructionArgumentNode("test", nodes.U32())
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestInstructionRemainingAccountsNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		value := nodes.NewBooleanValueNode(true, nodes.Boolean())
		node := nodes.NewConcreteInstructionRemainingAccountsNode(value)
		assert.Equal(t, nodes.NodeKindInstructionRemainingAccounts, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		value := nodes.NewBooleanValueNode(true, nodes.Boolean())
		node := nodes.NewConcreteInstructionRemainingAccountsNode(value)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		value := nodes.NewBooleanValueNode(true, nodes.Boolean())
		node := nodes.NewConcreteInstructionRemainingAccountsNode(value)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestInstructionByteDeltaNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConcreteInstructionByteDeltaNode(value)
		assert.Equal(t, nodes.NodeKindInstructionByteDelta, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConcreteInstructionByteDeltaNode(value)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConcreteInstructionByteDeltaNode(value)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
