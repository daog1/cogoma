package typeNodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestSizePrefixTypeNode(t *testing.T) {
	t.Run("CreateSizePrefixTypeNode", func(t *testing.T) {
		// Create size prefix type node
		innerType := nodes.Utf8String()
		prefixType := nodes.U32()
		sizePrefixNode := nodes.SizePrefix(innerType, prefixType)

		// Validate the node
		if err := sizePrefixNode.Validate(); err != nil {
			t.Errorf("SizePrefixTypeNode validation failed: %v", err)
		}

		// Check kind
		if sizePrefixNode.Kind() != nodes.NodeKindSizePrefixType {
			t.Errorf("Expected kind %s, got %s", nodes.NodeKindSizePrefixType, sizePrefixNode.Kind())
		}

		// Check inner type
		if sizePrefixNode.Type() != innerType {
			t.Errorf("Inner type mismatch")
		}

		// Check prefix type
		if sizePrefixNode.GetPrefix() != prefixType {
			t.Errorf("Prefix type mismatch")
		}

		// Test type info
		typeInfo := sizePrefixNode.GetTypeInfo()
		if typeInfo.IsSized {
			t.Error("SizePrefixTypeNode should not be sized when inner type is string")
		}
	})

	t.Run("SizePrefixTypeNodeWithSizedTypes", func(t *testing.T) {
		// Create inner type (u64 - sized)
		innerType := nodes.U64()

		// Create prefix type (u32 - sized)
		prefixType := nodes.U32()

		// Create size prefix type node
		sizePrefixNode := nodes.NewSizePrefixTypeNode(innerType, prefixType)

		// Validate the node
		if err := sizePrefixNode.Validate(); err != nil {
			t.Errorf("SizePrefixTypeNode validation failed: %v", err)
		}

		// Test type info
		typeInfo := sizePrefixNode.GetTypeInfo()
		if !typeInfo.IsSized {
			t.Error("SizePrefixTypeNode should be sized when both inner and prefix types are sized")
		}

		if typeInfo.Size == nil {
			t.Error("Size should not be nil when types are sized")
		} else {
			expectedSize := 8 + 4 // u64 (8 bytes) + u32 (4 bytes)
			if *typeInfo.Size != expectedSize {
				t.Errorf("Expected size %d, got %d", expectedSize, *typeInfo.Size)
			}
		}
	})

	t.Run("SizePrefixTypeNodeBuilder", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create prefix type (u32)
		prefixType := nodes.U32()

		// Create size prefix type node using builder
		builder := nodes.NewSizePrefixTypeNodeBuilder()
		sizePrefixNode, err := builder.
			WithType(innerType).
			WithPrefix(prefixType).
			Build()

		if err != nil {
			t.Errorf("SizePrefixTypeNodeBuilder failed: %v", err)
		}

		// Validate the node
		if err := sizePrefixNode.Validate(); err != nil {
			t.Errorf("SizePrefixTypeNode validation failed: %v", err)
		}

		// Check inner type
		if sizePrefixNode.Type() != innerType {
			t.Errorf("Inner type mismatch")
		}

		// Check prefix type
		if sizePrefixNode.GetPrefix() != prefixType {
			t.Errorf("Prefix type mismatch")
		}
	})

	t.Run("SizePrefixTypeNodeBuilderMissingInnerType", func(t *testing.T) {
		// Create prefix type (u32)
		prefixType := nodes.U32()

		// Try to create size prefix type node without inner type
		builder := nodes.NewSizePrefixTypeNodeBuilder()
		_, err := builder.
			WithPrefix(prefixType).
			Build()

		if err == nil {
			t.Error("Expected error when inner type is missing")
		}
	})

	t.Run("SizePrefixTypeNodeBuilderMissingPrefix", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Try to create size prefix type node without prefix
		builder := nodes.NewSizePrefixTypeNodeBuilder()
		_, err := builder.
			WithType(innerType).
			Build()

		if err == nil {
			t.Error("Expected error when prefix is missing")
		}
	})

	t.Run("SizePrefixTypeNodeClone", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create prefix type (u32)
		prefixType := nodes.U32()

		// Create size prefix type node
		originalNode := nodes.NewSizePrefixTypeNode(innerType, prefixType)

		// Clone the node
		clonedNode := originalNode.Clone()

		// Check that cloned node is of correct type
		sizePrefixNode, ok := clonedNode.(*nodes.SizePrefixTypeNode)
		if !ok {
			t.Errorf("Cloned node is not of type SizePrefixTypeNode")
		}

		// Validate the cloned node
		if err := sizePrefixNode.Validate(); err != nil {
			t.Errorf("Cloned SizePrefixTypeNode validation failed: %v", err)
		}

		// Check that cloned node has same properties
		if sizePrefixNode.Type().Kind() != innerType.Kind() {
			t.Errorf("Cloned node has different inner type")
		}

		if sizePrefixNode.GetPrefix().Kind() != prefixType.Kind() {
			t.Errorf("Cloned node has different prefix type")
		}
	})

	t.Run("SizePrefixHelperFunction", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create prefix type (u32)
		prefixType := nodes.U32()

		// Create size prefix type node using helper function
		sizePrefixNode := nodes.SizePrefix(innerType, prefixType)

		// Validate the node
		if err := sizePrefixNode.Validate(); err != nil {
			t.Errorf("SizePrefix helper function failed: %v", err)
		}

		// Check inner type
		if sizePrefixNode.Type() != innerType {
			t.Errorf("Inner type mismatch")
		}

		// Check prefix type
		if sizePrefixNode.GetPrefix() != prefixType {
			t.Errorf("Prefix type mismatch")
		}
	})
}
