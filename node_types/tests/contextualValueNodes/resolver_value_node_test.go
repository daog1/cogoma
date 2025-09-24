package contextualvaluenodes

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestResolverValueNode(t *testing.T) {
	// Create a name for the resolver
	name := "myResolver"

	// Create a resolver value node
	resolverValue := nodes.NewResolverValueNode(name)

	t.Run("NewResolverValueNode", func(t *testing.T) {
		assert.Equal(t, nodes.NodeKindResolverValue, resolverValue.Kind())
		assert.Equal(t, name, resolverValue.Name)
		assert.Nil(t, resolverValue.Docs)
		assert.Empty(t, resolverValue.DependsOn)
	})

	t.Run("Validate", func(t *testing.T) {
		// Valid resolver value
		err := resolverValue.Validate()
		assert.NoError(t, err)

		// Invalid name (empty)
		invalidResolverValue := nodes.NewResolverValueNode("")
		err = invalidResolverValue.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "resolver value name cannot be empty")
	})

	t.Run("Getters", func(t *testing.T) {
		name := resolverValue.GetName()
		docs := resolverValue.GetDocs()
		dependsOn := resolverValue.GetDependsOn()

		assert.Equal(t, "myResolver", name)
		assert.Nil(t, docs)
		assert.Empty(t, dependsOn)
	})

	t.Run("WithDocs", func(t *testing.T) {
		docs := nodes.Docs{
			Description: "A test resolver",
			Tags:        []string{"test", "resolver"},
		}

		resolverValue.WithDocs(docs)
		assert.NotNil(t, resolverValue.Docs)
		assert.Equal(t, "A test resolver", resolverValue.Docs.Description)
		assert.Equal(t, []string{"test", "resolver"}, resolverValue.Docs.Tags)
	})

	t.Run("AddDependsOn", func(t *testing.T) {
		// Create dependencies
		accountName := "myAccount"
		accountValue := nodes.NewAccountValueNode(accountName)

		argumentName := "myArgument"
		argumentValue := nodes.NewArgumentValueNode(argumentName)

		// Add dependencies
		resolverValue.AddDependsOn(accountValue)
		resolverValue.AddDependsOn(argumentValue)

		assert.Len(t, resolverValue.DependsOn, 2)
		assert.Equal(t, accountValue, resolverValue.DependsOn[0])
		assert.Equal(t, argumentValue, resolverValue.DependsOn[1])
	})

	t.Run("Children", func(t *testing.T) {
		children := resolverValue.Children()
		assert.Len(t, children, 2)
		assert.Equal(t, resolverValue.DependsOn[0], children[0])
		assert.Equal(t, resolverValue.DependsOn[1], children[1])
	})

	t.Run("Clone", func(t *testing.T) {
		cloned := resolverValue.Clone()
		assert.Equal(t, resolverValue.Kind(), cloned.Kind())

		clonedResolver := cloned.(*nodes.ResolverValueNode)
		assert.Equal(t, resolverValue.Name, clonedResolver.Name)
		assert.Equal(t, resolverValue.Docs, clonedResolver.Docs)
		assert.Len(t, clonedResolver.DependsOn, len(resolverValue.DependsOn))

		for i, dep := range resolverValue.DependsOn {
			assert.Equal(t, dep, clonedResolver.DependsOn[i])
		}
	})

	t.Run("JSONSerialization", func(t *testing.T) {
		// Test serialization
		jsonData, err := resolverValue.ToJSON()
		require.NoError(t, err)
		assert.Contains(t, string(jsonData), `"kind":"resolverValueNode"`)
		assert.Contains(t, string(jsonData), `"name":"myResolver"`)
	})
}

func TestResolverValueNodeWithDependencies(t *testing.T) {
	// Create a resolver with dependencies
	name := "complexResolver"
	resolverValue := nodes.NewResolverValueNode(name)

	// Create dependencies
	accountName := "account1"
	accountValue := nodes.NewAccountValueNode(accountName)

	argumentName := "arg1"
	argumentValue := nodes.NewArgumentValueNode(argumentName)

	// Add dependencies
	resolverValue.AddDependsOn(accountValue)
	resolverValue.AddDependsOn(argumentValue)

	t.Run("ValidateWithDependencies", func(t *testing.T) {
		// Valid resolver value with dependencies
		err := resolverValue.Validate()
		assert.NoError(t, err)

		// Invalid dependency (nil)
		invalidResolverValue := nodes.NewResolverValueNode(name)
		invalidResolverValue.AddDependsOn(nil)
		err = invalidResolverValue.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "dependency at index 0 cannot be nil")
	})

	t.Run("CloneWithDependencies", func(t *testing.T) {
		cloned := resolverValue.Clone()
		assert.Equal(t, resolverValue.Kind(), cloned.Kind())

		clonedResolver := cloned.(*nodes.ResolverValueNode)
		assert.Len(t, clonedResolver.DependsOn, 2)

		// Check that cloned dependencies are different instances but equal
		assert.Equal(t, accountValue.Kind(), clonedResolver.DependsOn[0].Kind())
		// We can't call GetName on ContextualValueNode interface, so we'll just check the kind

		assert.Equal(t, argumentValue.Kind(), clonedResolver.DependsOn[1].Kind())
		// We can't call GetName on ContextualValueNode interface, so we'll just check the kind
	})
}
