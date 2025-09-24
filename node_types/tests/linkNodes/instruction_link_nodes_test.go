package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestInstructionAccountLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewInstructionAccountLinkNode("accountName", nil)
		assert.Equal(t, nodes.NodeKind("instructionAccountLinkNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewInstructionAccountLinkNode("accountName", nil)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewInstructionAccountLinkNode("accountName", nil)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(nodes.LinkNode).GetName())
	})
}

func TestInstructionArgumentLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewInstructionArgumentLinkNode("argumentName", nil)
		assert.Equal(t, nodes.NodeKind("instructionArgumentLinkNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewInstructionArgumentLinkNode("argumentName", nil)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewInstructionArgumentLinkNode("argumentName", nil)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(nodes.LinkNode).GetName())
	})
}