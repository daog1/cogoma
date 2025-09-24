package contextualvaluenodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestConditionalValueNode(t *testing.T) {
	// Create an account value node as condition
	accountName := "myAccount"
	accountValue := nodes.NewAccountValueNode(accountName)

	// Create a conditional value node
	conditionalValue := nodes.NewConditionalValueNode(accountValue)

	t.Run("NewConditionalValueNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindConditionalValue, conditionalValue.Kind())
		assert.Equal(t, accountValue, conditionalValue.Condition)
		assert.Nil(t, conditionalValue.Value)
		assert.Nil(t, conditionalValue.IfTrue)
		assert.Nil(t, conditionalValue.IfFalse)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid conditional value
		err := conditionalValue.Validate()
		assert.NoError(t, err)
	})

	t.Run("Children", func(t *testing.T) {
		// Without value
		children := conditionalValue.Children()
		assert.Len(t, children, 1)
		assert.Equal(t, accountValue, children[0])

		// With value
		numberType := nodes.U32()
		numberValue := nodes.NewNumberValueNode(42.0, numberType)
		conditionalValueWithValue := nodes.NewConditionalValueNode(accountValue)
		conditionalValueWithValue.Value = numberValue

		childrenWithValue := conditionalValueWithValue.Children()
		assert.Len(t, childrenWithValue, 2)
		assert.Equal(t, accountValue, childrenWithValue[0])
		assert.Equal(t, numberValue, childrenWithValue[1])
	})

	t.Run("Getters", func(t *testing.T) {
		condition := conditionalValue.GetCondition()
		value := conditionalValue.GetValue()
		ifTrue := conditionalValue.GetIfTrue()
		ifFalse := conditionalValue.GetIfFalse()

		assert.Equal(t, accountValue, condition)
		assert.Nil(t, value)
		assert.Nil(t, ifTrue)
		assert.Nil(t, ifFalse)
	})

	t.Run("Withers", func(t *testing.T) {
		// Create a value
		numberType := nodes.U32()
		numberValue := nodes.NewNumberValueNode(42.0, numberType)

		// Set value
		conditionalValue.WithValue(numberValue)
		assert.Equal(t, numberValue, conditionalValue.Value)

		// Set ifTrue
		ifTrueValue := "trueValue"
		conditionalValue.WithIfTrue(ifTrueValue)
		assert.Equal(t, ifTrueValue, conditionalValue.IfTrue)

		// Set ifFalse
		ifFalseValue := "falseValue"
		conditionalValue.WithIfFalse(ifFalseValue)
		assert.Equal(t, ifFalseValue, conditionalValue.IfFalse)
	})

	t.Run("Clone", func(t *testing.T) {
		// Set up the conditional value with all fields
		numberType := nodes.U32()
		numberValue := nodes.NewNumberValueNode(42.0, numberType)
		ifTrueValue := "trueValue"
		ifFalseValue := "falseValue"

		conditionalValue.WithValue(numberValue)
		conditionalValue.WithIfTrue(ifTrueValue)
		conditionalValue.WithIfFalse(ifFalseValue)

		// Clone
		cloned := conditionalValue.Clone()
		assert.Equal(t, conditionalValue.Kind(), cloned.Kind())

		clonedConditional := cloned.(*nodes.ConditionalValueNode)
		assert.Equal(t, conditionalValue.Condition, clonedConditional.Condition)
		assert.Equal(t, conditionalValue.Value, clonedConditional.Value)
		// Note: For simplicity, we're not deep cloning IfTrue and IfFalse in our implementation
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := conditionalValue.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"conditionalValueNode"`)
	})
}
