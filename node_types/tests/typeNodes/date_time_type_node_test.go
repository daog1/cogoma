package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestDateTimeTypeNode(t *testing.T) {
	// Create a number type node for the dateTime
	numberType := nodes.U64()

	// Create a dateTime type node
	dateTimeType := nodes.NewDateTimeTypeNode(numberType)

	t.Run("NewDateTimeTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindDateTimeType, dateTimeType.Kind())
		assert.Equal(t, numberType, dateTimeType.Number)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid dateTime type
		err := dateTimeType.Validate()
		assert.NoError(t, err)

		// Invalid number type (nil)
		baseTypeNode := &nodes.BaseTypeNode{}
		SetPrivateField(baseTypeNode, "kind", nodes.NodeKindDateTimeType)
		invalidDateTimeType := &nodes.DateTimeTypeNode{
			BaseTypeNode: *baseTypeNode,
			Number:       nil,
		}
		err = invalidDateTimeType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "dateTime number type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := dateTimeType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, numberType, children[0])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := dateTimeType.Clone()
		assert.Equal(t, dateTimeType.Kind(), cloned.Kind())

		// Check that the cloned number is a different instance but equal
		clonedNumber := cloned.(*nodes.DateTimeTypeNode).Number
		assert.Equal(t, numberType.Kind(), clonedNumber.Kind())
		assert.Equal(t, numberType.Format, clonedNumber.Format)
		assert.Equal(t, numberType.Endian, clonedNumber.Endian)
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := dateTimeType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"dateTimeTypeNode"`)
	})
}

func TestDateTimeTypeNodeWithDifferentNumberFormats(t *testing.T) {
	formats := []nodes.NumberFormat{
		nodes.NumberFormatU32,
		nodes.NumberFormatU64,
		nodes.NumberFormatI32,
		nodes.NumberFormatI64,
	}

	for _, format := range formats {
		numberType := nodes.NewNumberTypeNode(format, nodes.EndiannessLittleEndian)
		dateTimeType := nodes.NewDateTimeTypeNode(numberType)

		err := dateTimeType.Validate()
		assert.NoError(t, err, "Format %s should be valid", format)

		cloned := dateTimeType.Clone()
		assert.Equal(t, dateTimeType.Kind(), cloned.Kind())
	}
}
