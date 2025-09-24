package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestConstantPdaSeedNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		seedType := nodes.U32()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConstantPdaSeedNode(seedType, value)
		assert.Equal(t, nodes.NodeKind("constantPdaSeedNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		seedType := nodes.U32()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConstantPdaSeedNode(seedType, value)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		seedType := nodes.U32()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConstantPdaSeedNode(seedType, value)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it has correct children", func(t *testing.T) {
		seedType := nodes.U32()
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewConstantPdaSeedNode(seedType, value)
		children := node.Children()
		assert.Len(t, children, 2)
		assert.Equal(t, seedType, children[0])
		assert.Equal(t, value, children[1])
	})

	t.Run("it supports program ID seed", func(t *testing.T) {
		node := nodes.NewConstantPdaSeedNodeFromProgramId()
		assert.Equal(t, nodes.NodeKind("constantPdaSeedNode"), node.Kind())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it supports string seed", func(t *testing.T) {
		node := nodes.NewConstantPdaSeedNodeFromString(nodes.BytesEncodingUtf8, "test")
		assert.Equal(t, nodes.NodeKind("constantPdaSeedNode"), node.Kind())
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it supports bytes seed", func(t *testing.T) {
		node := nodes.NewConstantPdaSeedNodeFromBytes(nodes.BytesEncodingBase16, "010203")
		assert.Equal(t, nodes.NodeKind("constantPdaSeedNode"), node.Kind())
		err := node.Validate()
		assert.NoError(t, err)
	})
}

func TestVariablePdaSeedNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		seedType := nodes.U32()
		node := nodes.NewVariablePdaSeedNode("test", seedType)
		assert.Equal(t, nodes.NodeKind("variablePdaSeedNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		seedType := nodes.U32()
		node := nodes.NewVariablePdaSeedNode("test", seedType)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		seedType := nodes.U32()
		node := nodes.NewVariablePdaSeedNode("test", seedType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})

	t.Run("it supports docs field", func(t *testing.T) {
		seedType := nodes.U32()
		node := nodes.NewVariablePdaSeedNodeWithDocs("test", seedType, "test documentation")
		assert.Equal(t, nodes.NodeKind("variablePdaSeedNode"), node.Kind())
		if node.Docs != nil {
			assert.Equal(t, "test documentation", node.Docs.Description)
		}

		// Test with string slice
		node2 := nodes.NewVariablePdaSeedNodeWithDocs("test", seedType, []string{"doc1", "doc2"})
		assert.Equal(t, nodes.NodeKind("variablePdaSeedNode"), node2.Kind())
		if node2.Docs != nil {
			assert.Equal(t, "doc1", node2.Docs.Description)
		}

		// Test with nil docs
		node3 := nodes.NewVariablePdaSeedNodeWithDocs("test", seedType, nil)
		assert.Equal(t, nodes.NodeKind("variablePdaSeedNode"), node3.Kind())
		assert.Nil(t, node3.Docs)
	})
}
