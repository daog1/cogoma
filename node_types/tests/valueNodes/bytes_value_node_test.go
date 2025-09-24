package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestBytesValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "SGVsbG8=")
		node.SetValueType(bytesType)
		assert.Equal(t, nodes.NodeKind("bytesValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "SGVsbG8=")
		node.SetValueType(bytesType)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "SGVsbG8=")
		node.SetValueType(bytesType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.Data, cloned.(*nodes.BytesValueNode).Data)
		assert.Equal(t, node.Encoding, cloned.(*nodes.BytesValueNode).Encoding)
	})

	t.Run("it returns children", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "SGVsbG8=")
		node.SetValueType(bytesType)
		children := node.Children()
		assert.Equal(t, 0, len(children))
	})

	t.Run("it returns correct value for base64", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "SGVsbG8=")
		node.SetValueType(bytesType)
		value := node.GetValue()
		bytes, ok := value.([]byte)
		assert.True(t, ok)
		assert.Equal(t, []byte("Hello"), bytes)
	})

	t.Run("it returns correct value for hex", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingHex, "48656c6c6f")
		node.SetValueType(bytesType)
		value := node.GetValue()
		bytes, ok := value.([]byte)
		assert.True(t, ok)
		assert.Equal(t, []byte("Hello"), bytes)
	})

	t.Run("it handles invalid encoding gracefully", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNode(nodes.BytesEncodingBase64, "InvalidBase64!")
		node.SetValueType(bytesType)
		value := node.GetValue()
		bytes, ok := value.([]byte)
		assert.True(t, ok)
		// Should return the raw bytes of the string when decoding fails
		assert.Equal(t, []byte("InvalidBase64!"), bytes)
	})

	t.Run("it creates from raw bytes", func(t *testing.T) {
		bytesType := nodes.Bytes()
		node := nodes.NewBytesValueNodeFromBytes([]byte("Hello"), bytesType)
		assert.Equal(t, nodes.BytesEncodingBase64, node.Encoding)
		assert.Equal(t, "SGVsbG8=", node.Data)
		value := node.GetValue()
		bytes, ok := value.([]byte)
		assert.True(t, ok)
		assert.Equal(t, []byte("Hello"), bytes)
	})
}
