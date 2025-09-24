package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestHiddenPrefixTypeNode(t *testing.T) {
	// Create a hiddenPrefix type node
	stringType := nodes.Utf8String()
	hiddenPrefixType := nodes.HiddenPrefix(
		stringType,
		*nodes.ConstU8(1),
		*nodes.ConstU8(2),
	)

	t.Run("NewHiddenPrefixTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindHiddenPrefixType, hiddenPrefixType.Kind())
		assert.Equal(t, stringType, hiddenPrefixType.Type)
		assert.Len(t, hiddenPrefixType.Prefix, 2)
		assert.Equal(t, *nodes.ConstU8(1), hiddenPrefixType.Prefix[0])
		assert.Equal(t, *nodes.ConstU8(2), hiddenPrefixType.Prefix[1])
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid hiddenPrefix type
		err := hiddenPrefixType.Validate()
		assert.NoError(t, err)
	})

	t.Run("Children", func(t *testing.T) {
		children := hiddenPrefixType.Children()
		assert.Len(t, children, 3) // 1 type + 2 prefix values
		assert.Equal(t, stringType, children[0])
		assert.Equal(t, &hiddenPrefixType.Prefix[0], children[1])
		assert.Equal(t, &hiddenPrefixType.Prefix[1], children[2])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := hiddenPrefixType.Clone()
		assert.Equal(t, hiddenPrefixType.Kind(), cloned.Kind())

		// Check that the cloned type is a different instance but equal
		clonedType := cloned.(*nodes.HiddenPrefixTypeNode).Type
		assert.Equal(t, stringType.Kind(), clonedType.Kind())
	})

	t.Run("AddPrefix", func(t *testing.T) {
		newConstantValue := *nodes.ConstU8(3)

		hiddenPrefixType.AddPrefix(newConstantValue)
		assert.Len(t, hiddenPrefixType.Prefix, 3)
		assert.Equal(t, newConstantValue, hiddenPrefixType.Prefix[2])
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := hiddenPrefixType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"hiddenPrefixTypeNode"`)
	})
}
