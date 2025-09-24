package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestZeroableOptionTypeNode(t *testing.T) {
	// Create a string type node for the zeroableOption item
	stringType := nodes.Utf8String()

	// Create a zeroableOption type node
	zeroableOptionType := nodes.NewZeroableOptionTypeNode(stringType)

	t.Run("NewZeroableOptionTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindZeroableOptionType, zeroableOptionType.Kind())
		assert.Equal(t, stringType, zeroableOptionType.Item)
		assert.Nil(t, zeroableOptionType.ZeroValue)
		// Check that it's nullable and not sized
		typeInfo := zeroableOptionType.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)
	})

	t.Run("NewZeroableOptionTypeNodeWithZeroValue", func(t *testing.T) {
		// Create a constant value node for zero value
		numberType := nodes.U8()
		numberValue := nodes.NewNumberValueNode(0.0, numberType)
		zeroValue := *nodes.NewConstantValueNode(numberType, numberValue)

		zeroableOptionTypeWithZero := nodes.NewZeroableOptionTypeNodeWithZeroValue(stringType, &zeroValue)
		assert.Equal(t, nodes.NodeKindZeroableOptionType, zeroableOptionTypeWithZero.Kind())
		assert.Equal(t, stringType, zeroableOptionTypeWithZero.Item)
		assert.NotNil(t, zeroableOptionTypeWithZero.ZeroValue)
		assert.Equal(t, &zeroValue, zeroableOptionTypeWithZero.ZeroValue)
		// Check that it's nullable and not sized
		typeInfo := zeroableOptionTypeWithZero.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid zeroableOption type
		err := zeroableOptionType.Validate()
		assert.NoError(t, err)

		// Invalid item type (nil)
		invalidZeroableOptionType := nodes.NewZeroableOptionTypeNode(nil)
		err = invalidZeroableOptionType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "zeroableOption item type cannot be nil")

		// Invalid zero value (empty struct)
		invalidZeroableOptionType2 := nodes.NewZeroableOptionTypeNode(stringType)
		invalidZeroableOptionType2.ZeroValue = &nodes.ConstantValueNode{}
		err = invalidZeroableOptionType2.Validate()
		assert.Error(t, err)
		// The error message may vary, but it should be about the invalid zero value
		assert.Contains(t, err.Error(), "invalid zeroableOption zero value")
	})

	t.Run("Children", func(t *testing.T) {
		// Without zero value
		children := zeroableOptionType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, stringType, children[0])

		// With zero value
		numberType := nodes.U8()
		numberValue := nodes.NewNumberValueNode(0.0, numberType)
		zeroValue := *nodes.NewConstantValueNode(numberType, numberValue)
		zeroableOptionTypeWithZero := nodes.NewZeroableOptionTypeNodeWithZeroValue(stringType, &zeroValue)

		childrenWithZero := zeroableOptionTypeWithZero.Children()
		assert.Len(t, childrenWithZero, 2)
		assert.Equal(t, stringType, childrenWithZero[0])
		assert.Equal(t, &zeroValue, childrenWithZero[1])
	})

	t.Run("Getters", func(t *testing.T) {
		item := zeroableOptionType.GetItem()
		zeroValue := zeroableOptionType.GetZeroValue()
		assert.Equal(t, stringType, item)
		assert.Nil(t, zeroValue)
	})

	t.Run("WithZeroValue", func(t *testing.T) {
		numberType := nodes.U8()
		numberValue := nodes.NewNumberValueNode(0.0, numberType)
		zeroValue := *nodes.NewConstantValueNode(numberType, numberValue)

		zeroableOptionType.WithZeroValue(&zeroValue)
		assert.NotNil(t, zeroableOptionType.ZeroValue)
		assert.Equal(t, &zeroValue, zeroableOptionType.ZeroValue)
	})

	t.Run("Clone", func(t *testing.T) {
		// Clone without zero value
		cloned := zeroableOptionType.Clone()
		assert.Equal(t, zeroableOptionType.Kind(), cloned.Kind())
		assert.Equal(t, zeroableOptionType.ZeroValue, cloned.(*nodes.ZeroableOptionTypeNode).ZeroValue)

		// Clone with zero value
		numberType := nodes.U8()
		numberValue := nodes.NewNumberValueNode(0.0, numberType)
		zeroValue := *nodes.NewConstantValueNode(numberType, numberValue)
		zeroableOptionTypeWithZero := nodes.NewZeroableOptionTypeNodeWithZeroValue(stringType, &zeroValue)

		clonedWithZero := zeroableOptionTypeWithZero.Clone()
		assert.Equal(t, zeroableOptionTypeWithZero.Kind(), clonedWithZero.Kind())
		assert.NotNil(t, clonedWithZero.(*nodes.ZeroableOptionTypeNode).ZeroValue)

		clonedZeroValue := clonedWithZero.(*nodes.ZeroableOptionTypeNode).ZeroValue
		assert.Equal(t, zeroValue.Type, clonedZeroValue.Type)
		// We can't access the Number field directly since it's not in the ValueNode interface
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization without zero value
		jsonData, err := zeroableOptionType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"zeroableOptionTypeNode"`)

		// Test serialization with zero value
		numberType := nodes.U8()
		numberValue := nodes.NewNumberValueNode(0.0, numberType)
		zeroValue := *nodes.NewConstantValueNode(numberType, numberValue)
		zeroableOptionTypeWithZero := nodes.NewZeroableOptionTypeNodeWithZeroValue(stringType, &zeroValue)

		jsonDataWithZero, err := zeroableOptionTypeWithZero.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonDataWithZero), `"zeroValue"`)
	})
}

func TestZeroableOptionTypeNodeWithDifferentTypes(t *testing.T) {
	// Test with different inner types
	stringType := nodes.Utf8String()
	numberType := nodes.U32()
	booleanType := nodes.Boolean()

	types := []nodes.TypeNode{stringType, numberType, booleanType}

	for _, nodeType := range types {
		zeroableOptionType := nodes.NewZeroableOptionTypeNode(nodeType)

		err := zeroableOptionType.Validate()
		assert.NoError(t, err, "Type %s should be valid", nodeType.Kind())

		// Check that it's nullable and not sized
		typeInfo := zeroableOptionType.GetTypeInfo()
		assert.True(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)

		cloned := zeroableOptionType.Clone()
		assert.Equal(t, zeroableOptionType.Kind(), cloned.Kind())
	}
}
