package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestDefinedTypeLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewDefinedTypeLinkNode("test")
		assert.Equal(t, nodes.NodeKindDefinedTypeLink, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewDefinedTypeLinkNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewDefinedTypeLinkNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it supports program field", func(t *testing.T) {
		program := nodes.NewProgramLinkNode("testProgram")
		node := nodes.NewDefinedTypeLinkNodeWithProgram("test", program)
		assert.Equal(t, program, node.GetProgram())
		
		// Test WithProgram method
		program2 := nodes.NewProgramLinkNode("testProgram2")
		node = nodes.NewDefinedTypeLinkNode("test").WithProgram(program2)
		assert.Equal(t, program2, node.GetProgram())
	})
}

func TestProgramLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewProgramLinkNode("test")
		assert.Equal(t, nodes.NodeKindProgramLink, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewProgramLinkNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewProgramLinkNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestAccountLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewAccountLinkNode("test")
		assert.Equal(t, nodes.NodeKindAccountLink, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewAccountLinkNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewAccountLinkNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestPdaLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewPdaLinkNode("test")
		assert.Equal(t, nodes.NodeKindPdaLink, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewPdaLinkNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewPdaLinkNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestInstructionLinkNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewInstructionLinkNode("test")
		assert.Equal(t, nodes.NodeKindInstructionLink, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewInstructionLinkNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewInstructionLinkNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
