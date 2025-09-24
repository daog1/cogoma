package contextualvaluenodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestResolverPdaSeedValueNode(t *testing.T) {
	// Create a PDA seed value node
	name := "mySeed"
	numberValue := nodes.NumberValue(42.0, nodes.U32())
	pdaSeedValue := nodes.NewResolverPdaSeedValueNode(name, numberValue)

	t.Run("NewResolverPdaSeedValueNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindPdaSeedValue, pdaSeedValue.Kind())
		assert.Equal(t, name, pdaSeedValue.Name)
		assert.Equal(t, numberValue, pdaSeedValue.Value)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid PDA seed value
		err := pdaSeedValue.Validate()
		assert.NoError(t, err)

		// Invalid name (empty)
		invalidPdaSeedValue := nodes.NewResolverPdaSeedValueNode("", numberValue)
		err = invalidPdaSeedValue.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "PDA seed value name cannot be empty")
	})

	t.Run("Getters", func(t *testing.T) {
		name := pdaSeedValue.GetName()
		value := pdaSeedValue.GetValue()

		assert.Equal(t, "mySeed", name)
		assert.Equal(t, numberValue, value)
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := pdaSeedValue.Clone()
		assert.Equal(t, pdaSeedValue.Kind(), cloned.Kind())

		clonedPdaSeed := cloned.(*nodes.ResolverPdaSeedValueNode)
		assert.Equal(t, pdaSeedValue.Name, clonedPdaSeed.Name)
		// Note: For simplicity, we're not deep cloning the Value in our implementation
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := pdaSeedValue.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"pdaSeedValueNode"`)
		assert.Contains(t, string(jsonData), `"name":"mySeed"`)
	})
}

func TestResolverPdaSeedValueNodeWithDifferentValueTypes(t *testing.T) {
	name := "testSeed"

	// Test with different value types
	numberType := nodes.U32()
	numberValue := nodes.NumberValue(42.0, numberType)

	stringType := nodes.Utf8String()
	stringValue := nodes.NewStringValueNode("test", stringType)

	// Test with account value
	accountName := "myAccount"
	accountValue := nodes.NewAccountValueNode(accountName)

	// Test with argument value
	argumentName := "myArgument"
	argumentValue := nodes.NewArgumentValueNode(argumentName)

	values := []interface{}{numberValue, stringValue, accountValue, argumentValue}

	for _, value := range values {
		pdaSeedValue := nodes.NewResolverPdaSeedValueNode(name, value)

		err := pdaSeedValue.Validate()
		assert.NoError(t, err, "Value type %T should be valid", value)

		cloned := pdaSeedValue.Clone()
		assert.Equal(t, pdaSeedValue.Kind(), cloned.Kind())
	}
}
