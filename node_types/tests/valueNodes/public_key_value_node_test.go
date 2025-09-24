package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestPublicKeyValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNode("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", publicKeyType)
		assert.Equal(t, nodes.NodeKind("publicKeyValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNode("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", publicKeyType)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNode("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", publicKeyType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.PublicKey, cloned.(*nodes.PublicKeyValueNode).PublicKey)
	})

	t.Run("it returns children", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNode("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", publicKeyType)
		children := node.Children()
		assert.Equal(t, 0, len(children))
	})

	t.Run("it creates with identifier", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNodeWithIdentifier("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", "myIdentifier", publicKeyType)
		assert.Equal(t, "myIdentifier", node.Identifier)
	})

	t.Run("it converts identifier to camelCase", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNodeWithIdentifier("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", "my_identifier", publicKeyType)
		assert.Equal(t, "myIdentifier", node.Identifier)
	})

	t.Run("it includes identifier in JSON when present", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNodeWithIdentifier("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", "myIdentifier", publicKeyType)
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.Contains(t, string(jsonData), "\"identifier\":\"myIdentifier\"")
	})

	t.Run("it excludes identifier from JSON when empty", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNode("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", publicKeyType)
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.NotContains(t, string(jsonData), "\"identifier\"")
	})

	t.Run("it clones with identifier", func(t *testing.T) {
		publicKeyType := nodes.PublicKey()
		node := nodes.NewPublicKeyValueNodeWithIdentifier("HqJgWgvkn5wMGU8LpzkRw8389N5Suvu2nZcmpya9JyJB", "myIdentifier", publicKeyType)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.PublicKey, cloned.(*nodes.PublicKeyValueNode).PublicKey)
		assert.Equal(t, node.Identifier, cloned.(*nodes.PublicKeyValueNode).Identifier)
	})
}
