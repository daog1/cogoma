package contextualvaluenodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
)

func TestAccountValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test_account")
		assert.Equal(t, nodes.NodeKindAccountValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test_account")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test_account")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(nodes.ContextualValueNode).(*nodes.AccountValueNode).GetName())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		node := nodes.NewAccountValueNode("test-account_name")
		assert.Equal(t, "testAccountName", node.GetName())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		node := nodes.NewAccountValueNode("")
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "account value name cannot be empty")
	})
}

func TestArgumentValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test_argument")
		assert.Equal(t, nodes.NodeKindArgumentValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test_argument")
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test_argument")
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(nodes.ContextualValueNode).(*nodes.ArgumentValueNode).GetName())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("test-argument_name")
		assert.Equal(t, "testArgumentName", node.GetName())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		node := nodes.NewArgumentValueNode("")
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "argument value name cannot be empty")
	})
}

func TestPayerValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		node := nodes.NewPayerValueNode()
		assert.Equal(t, nodes.NodeKindPayerValue, node.Kind())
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
		assert.Equal(t, nodes.NodeKindIdentityValue, node.Kind())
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
		assert.Equal(t, nodes.NodeKindProgramIdValue, node.Kind())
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
		pdaLink := nodes.NewPdaLinkNode("test_pda")
		node := nodes.NewPdaValueNode(pdaLink)
		assert.Equal(t, nodes.NodeKindPdaValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test_pda")
		node := nodes.NewPdaValueNode(pdaLink)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test_pda")
		node := nodes.NewPdaValueNode(pdaLink)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetPda(), cloned.(nodes.ContextualValueNode).(*nodes.PdaValueNode).GetPda())
	})

	t.Run("it returns error when PDA is nil", func(t *testing.T) {
		node := nodes.NewPdaValueNode(nil)
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "PDA value PDA cannot be nil")
	})

	t.Run("it has correct getters", func(t *testing.T) {
		pdaLink := nodes.NewPdaLinkNode("test_pda")
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		seed := nodes.NewPdaSeedValueNode("seed1", seedValue)
		node := nodes.NewPdaValueNode(pdaLink, seed)
		
		assert.Equal(t, pdaLink, node.GetPda())
		assert.Equal(t, []*nodes.PdaSeedValueNode{seed}, node.GetSeeds())
	})
}

func TestPdaSeedValueNode(t *testing.T) {
	t.Run("it returns the right node kind", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test_seed", seedValue)
		assert.Equal(t, nodes.NodeKindPdaSeedValue, node.Kind())
	})

	t.Run("it can be validated", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test_seed", seedValue)
		err := node.Validate()
		assert.NoError(t, err)
	})

	t.Run("it can clone", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test_seed", seedValue)
		cloned := node.Clone()
		assert.Equal(t, node.Kind(), cloned.Kind())
		assert.Equal(t, node.GetName(), cloned.(nodes.ContextualValueNode).(*nodes.PdaSeedValueNode).GetName())
		assert.Equal(t, node.GetValue().Kind(), cloned.(nodes.ContextualValueNode).(*nodes.PdaSeedValueNode).GetValue().Kind())
	})

	t.Run("it converts name to camelCase", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test-seed_name", seedValue)
		assert.Equal(t, "testSeedName", node.GetName())
	})

	t.Run("it returns error when name is empty", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("", seedValue)
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "PDA seed value name cannot be empty")
	})

	t.Run("it returns error when value is nil", func(t *testing.T) {
		node := nodes.NewPdaSeedValueNode("test_seed", nil)
		err := node.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "PDA seed value cannot be nil")
	})

	t.Run("it has correct getters", func(t *testing.T) {
		seedValue := nodes.NewNumberValueNode(42, nodes.U32())
		node := nodes.NewPdaSeedValueNode("test_seed", seedValue)
		
		assert.Equal(t, "testSeed", node.GetName())
		assert.Equal(t, seedValue, node.GetValue())
	})
}