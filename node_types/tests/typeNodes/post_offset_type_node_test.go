package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestPostOffsetTypeNode(t *testing.T) {
	// Create a postOffset type node
	stringType := nodes.Utf8String()
	postOffsetType := nodes.PostOffset(stringType, 10, nodes.PostOffsetStrategyAbsolute)

	t.Run("NewPostOffsetTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindPostOffsetType, postOffsetType.Kind())
		assert.Equal(t, 10, postOffsetType.GetOffset())
		assert.Equal(t, nodes.PostOffsetStrategyAbsolute, postOffsetType.GetStrategy())
		assert.Equal(t, stringType, postOffsetType.GetType())
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid postOffset type
		err := postOffsetType.Validate()
		assert.NoError(t, err)

		// Invalid strategy
		postOffsetTypeInvalid := nodes.NewPostOffsetTypeNode(stringType, 10, "invalid")
		err = postOffsetTypeInvalid.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid postOffset strategy")

		// Invalid type (nil)
		postOffsetTypeNil := nodes.NewPostOffsetTypeNode(nil, 10, nodes.PostOffsetStrategyAbsolute)
		err = postOffsetTypeNil.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "postOffset type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := postOffsetType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, stringType, children[0])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := postOffsetType.Clone()
		assert.Equal(t, postOffsetType.Kind(), cloned.Kind())
		assert.Equal(t, postOffsetType.GetOffset(), cloned.(*nodes.PostOffsetTypeNode).GetOffset())
		assert.Equal(t, postOffsetType.GetStrategy(), cloned.(*nodes.PostOffsetTypeNode).GetStrategy())

		// Check that the cloned type is a different instance but equal
		clonedType := cloned.(*nodes.PostOffsetTypeNode).GetType()
		assert.Equal(t, stringType.Kind(), clonedType.Kind())
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := postOffsetType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"postOffsetTypeNode"`)
		assert.Contains(t, string(jsonData), `"offset":10`)
		assert.Contains(t, string(jsonData), `"strategy":"absolute"`)
	})
}

func TestPostOffsetTypeNodeWithDifferentStrategies(t *testing.T) {
	stringType := nodes.Utf8String()
	strategies := []nodes.PostOffsetStrategy{
		nodes.PostOffsetStrategyAbsolute,
		nodes.PostOffsetStrategyPadded,
		nodes.PostOffsetStrategyPreOffset,
		nodes.PostOffsetStrategyRelative,
	}

	for _, strategy := range strategies {
		postOffsetType := nodes.NewPostOffsetTypeNode(stringType, 5, strategy)

		err := postOffsetType.Validate()
		assert.NoError(t, err, "Strategy %s should be valid", strategy)

		cloned := postOffsetType.Clone()
		assert.Equal(t, postOffsetType.Kind(), cloned.Kind())
		assert.Equal(t, strategy, cloned.(*nodes.PostOffsetTypeNode).GetStrategy())
	}
}
