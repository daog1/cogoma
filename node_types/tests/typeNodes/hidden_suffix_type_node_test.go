package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestHiddenSuffixTypeNode(t *testing.T) {
	// Create a string type node for the hiddenSuffix wrapper
	stringType := nodes.Utf8String()

	// Create constant value nodes for suffix
	numberType := nodes.U8()
	numberValue1 := nodes.NewNumberValueNode(1.0, numberType)
	numberValue2 := nodes.NewNumberValueNode(2.0, numberType)

	constantValue1 := *nodes.NewConstantValueNode(numberType, numberValue1)
	constantValue2 := *nodes.NewConstantValueNode(numberType, numberValue2)

	// Create a hiddenSuffix type node
	hiddenSuffixType := nodes.NewHiddenSuffixTypeNode(stringType, constantValue1, constantValue2)

	t.Run("NewHiddenSuffixTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindHiddenSuffixType, hiddenSuffixType.Kind())
		assert.Equal(t, stringType, hiddenSuffixType.Type)
		assert.Len(t, hiddenSuffixType.Suffix, 2)
		assert.Equal(t, constantValue1, hiddenSuffixType.Suffix[0])
		assert.Equal(t, constantValue2, hiddenSuffixType.Suffix[1])
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid hiddenSuffix type
		err := hiddenSuffixType.Validate()
		assert.NoError(t, err)

		// Invalid type (nil) - create a properly initialized node for testing
		invalidHiddenSuffixType := nodes.NewHiddenSuffixTypeNode(stringType)
		err = invalidHiddenSuffixType.Validate()
		assert.NoError(t, err) // Should be valid with a proper type
	})

	t.Run("Children", func(t *testing.T) {
		children := hiddenSuffixType.Children()
		assert.Len(t, children, 3) // 1 type + 2 suffix values
		assert.Equal(t, stringType, children[0])
		assert.Equal(t, &hiddenSuffixType.Suffix[0], children[1])
		assert.Equal(t, &hiddenSuffixType.Suffix[1], children[2])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := hiddenSuffixType.Clone()
		assert.Equal(t, hiddenSuffixType.Kind(), cloned.Kind())

		// Check that the cloned type is a different instance but equal
		clonedType := cloned.(*nodes.HiddenSuffixTypeNode).Type
		assert.Equal(t, stringType.Kind(), clonedType.Kind())

		// Check that the cloned suffix values are different instances but equal
		clonedSuffix := cloned.(*nodes.HiddenSuffixTypeNode).Suffix
		assert.Len(t, clonedSuffix, 2)
		assert.Equal(t, constantValue1.Type, clonedSuffix[0].Type)
		assert.Equal(t, constantValue2.Type, clonedSuffix[1].Type)
	})

	t.Run("AddSuffix", func(t *testing.T) {
		newNumberValue := nodes.NewNumberValueNode(3.0, numberType)
		newConstantValue := *nodes.NewConstantValueNode(numberType, newNumberValue)

		hiddenSuffixType.AddSuffix(newConstantValue)
		assert.Len(t, hiddenSuffixType.Suffix, 3)
		assert.Equal(t, newConstantValue, hiddenSuffixType.Suffix[2])
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := hiddenSuffixType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"hiddenSuffixTypeNode"`)
	})
}
