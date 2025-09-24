package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestRemainderOptionTypeNode(t *testing.T) {
	// Create a string type node for the remainderOption item
	stringType := nodes.Utf8String()

	// Create a remainderOption type node
	remainderOptionType := nodes.NewRemainderOptionTypeNode(stringType)

	t.Run("NewRemainderOptionTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindRemainderOptionType, remainderOptionType.Kind())
		assert.Equal(t, stringType, remainderOptionType.Item)
		// Check that it's nullable and not sized
		typeInfo := remainderOptionType.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid remainderOption type
		err := remainderOptionType.Validate()
		assert.NoError(t, err)

		// Invalid item type (nil)
		baseTypeNode := &nodes.BaseTypeNode{}
		SetPrivateField(baseTypeNode, "kind", nodes.NodeKindRemainderOptionType)
		invalidRemainderOptionType := &nodes.RemainderOptionTypeNode{
			BaseTypeNode: *baseTypeNode,
			Item:         nil,
		}
		err = invalidRemainderOptionType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "remainderOption item type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := remainderOptionType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, stringType, children[0])
	})

	t.Run("GetItem", func(t *testing.T) {
		item := remainderOptionType.GetItem()
		assert.Equal(t, stringType, item)
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := remainderOptionType.Clone()
		assert.Equal(t, remainderOptionType.Kind(), cloned.Kind())

		// Check that the cloned item is a different instance but equal
		clonedItem := cloned.(*nodes.RemainderOptionTypeNode).Item
		assert.Equal(t, stringType.Kind(), clonedItem.Kind())
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := remainderOptionType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"remainderOptionTypeNode"`)
	})
}

func TestRemainderOptionTypeNodeWithDifferentTypes(t *testing.T) {
	// Test with different inner types
	stringType := nodes.Utf8String()
	numberType := nodes.U32()
	booleanType := nodes.Boolean()

	types := []nodes.TypeNode{stringType, numberType, booleanType}

	for _, nodeType := range types {
		remainderOptionType := nodes.NewRemainderOptionTypeNode(nodeType)

		err := remainderOptionType.Validate()
		assert.NoError(t, err, "Type %s should be valid", nodeType.Kind())

		// Check that it's nullable and not sized
		typeInfo := remainderOptionType.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)

		cloned := remainderOptionType.Clone()
		assert.Equal(t, remainderOptionType.Kind(), cloned.Kind())
	}
}
