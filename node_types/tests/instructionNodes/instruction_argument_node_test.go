package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestInstructionArgumentNodeWithDefaultValueStrategy(t *testing.T) {
	t.Run("it supports defaultValueStrategy", func(t *testing.T) {
		// Create an instruction argument node with default value strategy
		strategy := nodes.DefaultValueStrategyOptional
		argType := nodes.U32()
		node := nodes.NewConcreteInstructionArgumentNode("testArgument", argType).
			WithDefaultValueStrategy(strategy)

		// Validate the node
		err := node.Validate()
		assert.NoError(t, err)

		// Check properties
		assert.Equal(t, nodes.NodeKindInstructionArgument, node.Kind())
		assert.Equal(t, "testArgument", node.GetName())
		assert.Equal(t, argType, node.GetType())
		assert.Equal(t, &strategy, node.GetDefaultValueStrategy())

		// Test JSON serialization
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.Contains(t, string(jsonData), "\"defaultValueStrategy\":\"optional\"")

		// Test cloning
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetDefaultValueStrategy(), cloned.(nodes.InstructionArgumentNode).GetDefaultValueStrategy())
	})

	t.Run("it supports omitted defaultValueStrategy", func(t *testing.T) {
		// Create an instruction argument node with omitted default value strategy
		strategy := nodes.DefaultValueStrategyOmitted
		argType := nodes.U32()
		node := nodes.NewConcreteInstructionArgumentNode("testArgument", argType).
			WithDefaultValueStrategy(strategy)

		// Validate the node
		err := node.Validate()
		assert.NoError(t, err)

		// Check properties
		assert.Equal(t, &strategy, node.GetDefaultValueStrategy())

		// Test JSON serialization
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.Contains(t, string(jsonData), "\"defaultValueStrategy\":\"omitted\"")
	})
}

func TestInstructionAccountNodeWithDefaultValue(t *testing.T) {
	t.Run("it supports defaultValue", func(t *testing.T) {
		// Create an instruction account node with default value
		defaultValue := nodes.NumberValue(42, nodes.U32())
		node := nodes.NewConcreteInstructionAccountNode("testAccount").
			WithDefaultValue(defaultValue)

		// Validate the node
		err := node.Validate()
		assert.NoError(t, err)

		// Check properties
		assert.Equal(t, nodes.NodeKindInstructionAccount, node.Kind())
		assert.Equal(t, "testAccount", node.GetName())
		assert.Equal(t, defaultValue, node.GetDefaultValue())

		// Test JSON serialization
		jsonData, err := node.ToJSON()
		assert.NoError(t, err)
		assert.Contains(t, string(jsonData), "\"defaultValue\":")

		// Test cloning
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		// Note: We're not deeply comparing the defaultValue here as that would require more complex comparison
	})
}
