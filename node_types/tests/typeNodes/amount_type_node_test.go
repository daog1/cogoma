package typeNodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestAmountTypeNode(t *testing.T) {
	// Create a number type node for the amount
	numberType := nodes.U64()

	// Create an amount type node
	amountType := nodes.NewAmountTypeNode(9, numberType)

	t.Run("NewAmountTypeNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindAmountType, amountType.Kind())
		assert.Equal(t, 9, amountType.Decimals)
		assert.Nil(t, amountType.Unit)
		assert.Equal(t, numberType, amountType.Number)
	})

	t.Run("NewAmountTypeNodeWithUnit", func(t *testing.T) {
		unit := "SOL"
		amountTypeWithUnit := nodes.NewAmountTypeNodeWithUnit(9, unit, numberType)
		assert.Equal(t, nodes.NodeKindAmountType, amountTypeWithUnit.Kind())
		assert.Equal(t, 9, amountTypeWithUnit.Decimals)
		assert.Equal(t, &unit, amountTypeWithUnit.Unit)
		assert.Equal(t, numberType, amountTypeWithUnit.Number)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid amount type
		err := amountType.Validate()
		assert.NoError(t, err)

		// Invalid decimals (negative)
		invalidAmountType := nodes.NewAmountTypeNode(-1, numberType)
		err = invalidAmountType.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "amount decimals must be non-negative")

		// Invalid number type (nil)
		baseTypeNode := &nodes.BaseTypeNode{}
		SetPrivateField(baseTypeNode, "kind", nodes.NodeKindAmountType)
		invalidAmountType2 := &nodes.AmountTypeNode{
			BaseTypeNode: *baseTypeNode,
			Decimals:     9,
			Number:       nil,
		}
		err = invalidAmountType2.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "amount number type cannot be nil")
	})

	t.Run("Children", func(t *testing.T) {
		children := amountType.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, numberType, children[0])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := amountType.Clone()
		assert.Equal(t, amountType.Kind(), cloned.Kind())
		assert.Equal(t, amountType.Decimals, cloned.(*nodes.AmountTypeNode).Decimals)
		assert.Equal(t, amountType.Unit, cloned.(*nodes.AmountTypeNode).Unit)

		// Check that the cloned number is a different instance but equal
		clonedNumber := cloned.(*nodes.AmountTypeNode).Number
		assert.Equal(t, numberType.Kind(), clonedNumber.Kind())
		assert.Equal(t, numberType.Format, clonedNumber.Format)
		assert.Equal(t, numberType.Endian, clonedNumber.Endian)
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := amountType.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"amountTypeNode"`)
		assert.Contains(t, string(jsonData), `"decimals":9`)

		// Test with unit
		unit := "SOL"
		amountTypeWithUnit := nodes.NewAmountTypeNodeWithUnit(9, unit, numberType)
		jsonDataWithUnit, err := amountTypeWithUnit.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonDataWithUnit), `"unit":"SOL"`)
	})
}

func TestAmountTypeNodeWithDifferentNumberFormats(t *testing.T) {
	formats := []nodes.NumberFormat{
		nodes.NumberFormatU8,
		nodes.NumberFormatU16,
		nodes.NumberFormatU32,
		nodes.NumberFormatU64,
		nodes.NumberFormatI8,
		nodes.NumberFormatI16,
		nodes.NumberFormatI32,
		nodes.NumberFormatI64,
	}

	for _, format := range formats {
		numberType := nodes.NewNumberTypeNode(format, nodes.EndiannessLittleEndian)
		amountType := nodes.NewAmountTypeNode(2, numberType)

		err := amountType.Validate()
		assert.NoError(t, err, "Format %s should be valid", format)

		cloned := amountType.Clone()
		assert.Equal(t, amountType.Kind(), cloned.Kind())
	}
}
