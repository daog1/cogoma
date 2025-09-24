package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestSolAmountTypeNode(t *testing.T) {
	// Create a number type node for the solAmount
	numberType := nodes.U64()

	// Create a solAmount type node
	solAmountType := nodes.NewSolAmountTypeNode(numberType)

	t.Run("NewSolAmountTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindSolAmountType, solAmountType.Kind())
		assert.Equal(t, numberType, solAmountType.Number)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid solAmount type
		err := solAmountType.Validate()
		assert.NoError(t, err)

		// Invalid number type (nil)
		baseTypeNode := &nodes.BaseTypeNode{}
		SetPrivateField(baseTypeNode, "kind", nodes.NodeKindSolAmountType)
		invalidSolAmountType := &nodes.SolAmountTypeNode{
			BaseTypeNode: *baseTypeNode,
			Number:       nil,
		}
		err = invalidSolAmountType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "solAmount number type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := solAmountType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, numberType, children[0])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := solAmountType.Clone()
		assert.Equal(t, solAmountType.Kind(), cloned.Kind())

		// Check that the cloned number is a different instance but equal
		clonedNumber := cloned.(*nodes.SolAmountTypeNode).Number
		assert.Equal(t, numberType.Kind(), clonedNumber.Kind())
		assert.Equal(t, numberType.Format, clonedNumber.Format)
		assert.Equal(t, numberType.Endian, clonedNumber.Endian)
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := solAmountType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"solAmountTypeNode"`)
	})
}

func TestSolAmountTypeNodeWithDifferentNumberFormats(t *testing.T) {
	formats := []nodes.NumberFormat{
		nodes.NumberFormatU64,
		nodes.NumberFormatI64,
		nodes.NumberFormatU32,
		nodes.NumberFormatU32,
	}

	for _, format := range formats {
		numberType := nodes.NewNumberTypeNode(format, nodes.EndiannessLittleEndian)
		solAmountType := nodes.NewSolAmountTypeNode(numberType)

		err := solAmountType.Validate()
		assert.NoError(t, err, "Format %s should be valid", format)

		cloned := solAmountType.Clone()
		assert.Equal(t, solAmountType.Kind(), cloned.Kind())
	}
}
