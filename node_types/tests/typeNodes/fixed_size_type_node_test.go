package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestFixedSizeTypeNode(t *testing.T) {
	// Create a string type node for the fixedSize wrapper
	stringType := nodes.Utf8String()

	// Create a fixedSize type node
	fixedSizeType := nodes.NewFixedSizeTypeNode(100, stringType)

	t.Run("NewFixedSizeTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindFixedSizeType, fixedSizeType.Kind())
		assert.Equal(t, 100, fixedSizeType.Size)
		assert.Equal(t, stringType, fixedSizeType.Type)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid fixedSize type
		err := fixedSizeType.Validate()
		assert.NoError(t, err)

		// Invalid size (negative)
		invalidFixedSizeType := nodes.NewFixedSizeTypeNode(-1, stringType)
		err = invalidFixedSizeType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "fixedSize type size must be non-negative")

		// Invalid type (nil)
		baseTypeNode := &nodes.BaseTypeNode{}
		SetPrivateField(baseTypeNode, "kind", nodes.NodeKindFixedSizeType)
		invalidFixedSizeType2 := &nodes.FixedSizeTypeNode{
			BaseTypeNode: *baseTypeNode,
			Size:         100,
			Type:         nil,
		}
		err = invalidFixedSizeType2.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "fixedSize type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := fixedSizeType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, stringType, children[0])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := fixedSizeType.Clone()
		assert.Equal(t, fixedSizeType.Kind(), cloned.Kind())
		assert.Equal(t, fixedSizeType.Size, cloned.(*nodes.FixedSizeTypeNode).Size)

		// Check that the cloned type is a different instance but equal
		clonedType := cloned.(*nodes.FixedSizeTypeNode).Type
		assert.Equal(t, stringType.Kind(), clonedType.Kind())
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := fixedSizeType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"fixedSizeTypeNode"`)
		assert.Contains(t, string(jsonData), `"size":100`)
	})
}

func TestFixedSizeTypeNodeWithDifferentTypes(t *testing.T) {
	// Test with different inner types
	stringType := nodes.Utf8String()
	numberType := nodes.U32()
	booleanType := nodes.Boolean()

	types := []nodes.TypeNode{stringType, numberType, booleanType}
	sizes := []int{50, 4, 1}

	for i, nodeType := range types {
		size := sizes[i]
		fixedSizeType := nodes.NewFixedSizeTypeNode(size, nodeType)

		err := fixedSizeType.Validate()
		assert.NoError(t, err, "Type %s with size %d should be valid", nodeType.Kind(), size)

		cloned := fixedSizeType.Clone()
		assert.Equal(t, fixedSizeType.Kind(), cloned.Kind())
	}
}
