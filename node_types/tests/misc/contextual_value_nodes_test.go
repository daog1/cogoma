package tests

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestAccountValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test")
		assert.Equal(t, nodes.NodeKind("accountValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestArgumentValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test")
		assert.Equal(t, nodes.NodeKind("argumentValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestPayerValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewPayerValueNode()
		assert.Equal(t, nodes.NodeKind("payerValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewPayerValueNode()
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewPayerValueNode()
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestIdentityValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewIdentityValueNode()
		assert.Equal(t, nodes.NodeKind("identityValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewIdentityValueNode()
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewIdentityValueNode()
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestProgramIdValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewProgramIdValueNode()
		assert.Equal(t, nodes.NodeKind("programIdValueNode"), node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewProgramIdValueNode()
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewProgramIdValueNode()
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestPdaValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test")
		node := nodes.NewPdaValueNode(pdaLink)
		assert.Equal(t, nodes.NodeKindPdaValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test")
		node := nodes.NewPdaValueNode(pdaLink)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test")
		node := nodes.NewPdaValueNode(pdaLink)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

func TestConstantPdaSeedValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", value)
		assert.Equal(t, nodes.NodeKindPdaSeedValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", value)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		value := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", value)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}

// TestVariablePdaSeedValueNode tests the variable PDA seed value functionality
// In the new implementation, this is handled by PdaSeedValueNode with different value types
func TestVariablePdaSeedValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		// Create a PdaSeedValueNode with a NumberValueNode as the value
		numberValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", numberValue)
		assert.Equal(t, nodes.NodeKindPdaSeedValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		numberValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", numberValue)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		numberValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test", numberValue)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
	})
}
