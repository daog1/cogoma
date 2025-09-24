package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestConstantDiscriminatorNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		bytesType := nodes.Bytes()
		bytesValue := nodes.NewBytesValueNodeFromBytes([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}, bytesType)
		constantValue := nodes.NewConstantValueNode(bytesType, bytesValue)
		node := nodes.NewConstantDiscriminatorNode(*constantValue, 0)
		assert.Equal(t, nodes.NodeKindConstantDiscriminator, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		bytesType := nodes.Bytes()
		bytesValue := nodes.NewBytesValueNodeFromBytes([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}, bytesType)
		constantValue := nodes.NewConstantValueNode(bytesType, bytesValue)
		node := nodes.NewConstantDiscriminatorNode(*constantValue, 0)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		bytesType := nodes.Bytes()
		bytesValue := nodes.NewBytesValueNodeFromBytes([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}, bytesType)
		constantValue := nodes.NewConstantValueNode(bytesType, bytesValue)
		node := nodes.NewConstantDiscriminatorNode(*constantValue, 0)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.Offset, cloned.(*nodes.ConstantDiscriminatorNode).Offset)
	})
}
func TestFieldDiscriminatorNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewFieldDiscriminatorNode("test", 0)
		assert.Equal(t, nodes.NodeKindFieldDiscriminator, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewFieldDiscriminatorNode("test", 0)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewFieldDiscriminatorNode("test", 0)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(*nodes.FieldDiscriminatorNode).GetName())
		assert.Equal(t, node.Offset, cloned.(*nodes.FieldDiscriminatorNode).Offset)
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		node := nodes.NewFieldDiscriminatorNode("my_test", 0)
		assert.Equal(t, "myTest", node.GetName())
	})

	t.Run("it creates with default offset", func(t *testing.T) {
		node := nodes.NewFieldDiscriminatorNodeWithDefaultOffset("test")
		assert.Equal(t, 0, node.Offset)
	})
}

func TestSizeDiscriminatorNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewSizeDiscriminatorNode("test", 32)
		assert.Equal(t, nodes.NodeKindSizeDiscriminator, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewSizeDiscriminatorNode("test", 32)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewSizeDiscriminatorNode("test", 32)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
