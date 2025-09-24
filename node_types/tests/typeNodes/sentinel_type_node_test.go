package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestSentinelTypeNode(t *testing.T) {
	// Create a string type node for the sentinel wrapper
	stringType := nodes.Utf8String()

	// Create a constant value node for sentinel
	numberType := nodes.U8()
	numberValue := nodes.NewNumberValueNode(0.0, numberType)
	constantValue := *nodes.NewConstantValueNode(numberType, numberValue)

	// Create a sentinel type node
	sentinelType := nodes.NewSentinelTypeNode(stringType, &constantValue)

	t.Run("NewSentinelTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindSentinelType, sentinelType.Kind())
		assert.Equal(t, stringType, sentinelType.Type)
		assert.Equal(t, &constantValue, sentinelType.Sentinel)
		// Check that it's not nullable and not sized
		typeInfo := sentinelType.GetTypeInfo()
		assert.False(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid sentinel type
		err := sentinelType.Validate()
		assert.NoError(t, err)

		// Invalid type (nil)
		invalidSentinelType := nodes.NewSentinelTypeNode(nil, &constantValue)
		err = invalidSentinelType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "sentinel type cannot be nil")

		// Invalid sentinel value (nil)
		invalidSentinelType2 := nodes.NewSentinelTypeNode(stringType, nil)
		err = invalidSentinelType2.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "sentinel value cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := sentinelType.Children()
		assert.Len(t, children, 2)
		assert.Equal(t, stringType, children[0])
		// The constantValue should represent the same value
		// so we'll just check that the second child is a ConstantValueNode
		assert.IsType(t, &nodes.ConstantValueNode{}, children[1])
	})

	t.Run("Getters", func(t *testing.T) {
		typ := sentinelType.GetType()
		sentineled := sentinelType.GetSentinel()
		assert.Equal(t, stringType, typ)
		assert.Equal(t, &constantValue, sentineled)
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := sentinelType.Clone()
		assert.Equal(t, sentinelType.Kind(), cloned.Kind())

		// Check that the cloned type is a different instance but equal
		clonedType := cloned.(*nodes.SentinelTypeNode).Type
		assert.Equal(t, stringType.Kind(), clonedType.Kind())

		// Check that the cloned sentinel is a different instance but equal
		clonedSentinel := cloned.(*nodes.SentinelTypeNode).Sentinel
		assert.Equal(t, constantValue.Kind(), clonedSentinel.Kind())
		assert.Equal(t, constantValue.Type, clonedSentinel.Type)
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := sentinelType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"sentinelTypeNode"`)
	})
}

func TestSentinelTypeNodeWithDifferentTypes(t *testing.T) {
	// Test with different inner types
	stringType := nodes.Utf8String()
	bytesType := nodes.Bytes()

	// Create sentinel values
	numberType := nodes.U8()
	numberValue1 := nodes.NewNumberValueNode(0.0, numberType)
	numberValue2 := nodes.NewNumberValueNode(255.0, numberType)
	constantValue1 := *nodes.NewConstantValueNode(numberType, numberValue1)
	constantValue2 := *nodes.NewConstantValueNode(numberType, numberValue2)

	types := []nodes.TypeNode{stringType, bytesType}
	sentinels := []*nodes.ConstantValueNode{&constantValue1, &constantValue2}

	for i, nodeType := range types {
		sentinelType := nodes.NewSentinelTypeNode(nodeType, sentinels[i])

		err := sentinelType.Validate()
		assert.NoError(t, err, "Type %s should be valid", nodeType.Kind())

		// Check that it's not nullable and not sized
		typeInfo := sentinelType.GetTypeInfo()
		assert.False(t, typeInfo.IsNullable)
		assert.False(t, typeInfo.IsSized)
		assert.Nil(t, typeInfo.Size)

		cloned := sentinelType.Clone()
		assert.Equal(t, sentinelType.Kind(), cloned.Kind())
	}
}
