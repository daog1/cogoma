package contextualvaluenodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestAccountBumpValueNode(t *testing.T) {
	// Create an account bump value node
	name := "myAccount"
	accountBumpValue := nodes.NewAccountBumpValueNode(name)

	t.Run("NewAccountBumpValueNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindAccountBumpValue, accountBumpValue.Kind())
		assert.Equal(t, name, accountBumpValue.Name)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid account bump value
		err := accountBumpValue.Validate()
		assert.NoError(t, err)

		// Invalid name (empty)
		invalidAccountBumpValue := nodes.NewAccountBumpValueNode("")
		err = invalidAccountBumpValue.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "account bump value name cannot be empty")
	})

	t.Run("GetName", func(t *testing.T) {
		name := accountBumpValue.GetName()
		assert.Equal(t, "myAccount", name)
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := accountBumpValue.Clone()
		assert.Equal(t, accountBumpValue.Kind(), cloned.Kind())
		assert.Equal(t, accountBumpValue.Name, cloned.(*nodes.AccountBumpValueNode).Name)
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := accountBumpValue.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"accountBumpValueNode"`)
		assert.Contains(t, string(jsonData), `"name":"myAccount"`)
	})
}
