package typeNodes

import (
	"testing"

	nodes "github.com/daog1/cogoma/node_types"
)

func TestOptionTypeNode(t *testing.T) {
	t.Run("NewOptionTypeNode", func(t *testing.T) {
		// Create option type node with default prefix
		innerType := nodes.Utf8String()
		optionNode := nodes.NewOptionTypeNode(innerType)

		// Validate the node
		if err := optionNode.Validate(); err != nil {
			t.Errorf("OptionTypeNode validation failed: %v", err)
		}

		// Check kind
		if optionNode.Kind() != nodes.NodeKindOptionType {
			t.Errorf("Expected kind %s, got %s", nodes.NodeKindOptionType, optionNode.Kind())
		}

		// Check inner type
		if optionNode.GetItem() != innerType {
			t.Errorf("Inner type mismatch")
		}

		// Check fixed property (should be false by default)
		if optionNode.GetFixed() {
			t.Error("Fixed property should be false by default")
		}

		// Check default prefix (should be u8)
		prefix := optionNode.GetPrefix()
		if prefix.Format != nodes.NumberFormatU8 {
			t.Error("Default prefix should be u8")
		}
	})

	t.Run("NewOptionTypeNodeWithFixed", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create option type node with fixed property
		optionNode := nodes.NewOptionTypeNodeWithFixed(innerType, true)

		// Validate the node
		if err := optionNode.Validate(); err != nil {
			t.Errorf("OptionTypeNode validation failed: %v", err)
		}

		// Check fixed property
		if !optionNode.GetFixed() {
			t.Error("Fixed property should be true")
		}

		// Check default prefix (should be u8)
		prefix := optionNode.GetPrefix()
		if prefix.Format != nodes.NumberFormatU8 {
			t.Error("Default prefix should be u8")
		}
	})

	t.Run("NewOptionTypeNodeWithPrefix", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create custom prefix (u32)
		prefix := nodes.U32()

		// Create option type node with custom prefix
		optionNode := nodes.NewOptionTypeNodeWithPrefix(innerType, *prefix)

		// Validate the node
		if err := optionNode.Validate(); err != nil {
			t.Errorf("OptionTypeNode validation failed: %v", err)
		}

		// Check fixed property (should be false by default)
		if optionNode.GetFixed() {
			t.Error("Fixed property should be false by default")
		}

		// Check custom prefix
		actualPrefix := optionNode.GetPrefix()
		if actualPrefix.Format != prefix.Format {
			t.Error("Custom prefix not set correctly")
		}
	})

	t.Run("NewOptionTypeNodeWithFixedAndPrefix", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create custom prefix (u32)
		prefix := nodes.U32()

		// Create option type node with fixed property and custom prefix
		optionNode := nodes.NewOptionTypeNodeWithFixedAndPrefix(innerType, true, *prefix)

		// Validate the node
		if err := optionNode.Validate(); err != nil {
			t.Errorf("OptionTypeNode validation failed: %v", err)
		}

		// Check fixed property
		if !optionNode.GetFixed() {
			t.Error("Fixed property should be true")
		}

		// Check custom prefix
		actualPrefix := optionNode.GetPrefix()
		if actualPrefix.Format != prefix.Format {
			t.Error("Custom prefix not set correctly")
		}
	})

	t.Run("OptionTypeNodeClone", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create option type node
		originalNode := nodes.NewOptionTypeNodeWithFixedAndPrefix(innerType, true, *nodes.U32())

		// Clone the node
		clonedNode := originalNode.Clone()

		// Check that cloned node is of correct type
		optionNode, ok := clonedNode.(*nodes.OptionTypeNode)
		if !ok {
			t.Errorf("Cloned node is not of type OptionTypeNode")
		}

		// Validate the cloned node
		if err := optionNode.Validate(); err != nil {
			t.Errorf("Cloned OptionTypeNode validation failed: %v", err)
		}

		// Check that cloned node has same properties
		if optionNode.GetItem().Kind() != innerType.Kind() {
			t.Errorf("Cloned node has different inner type")
		}

		if optionNode.GetFixed() != originalNode.GetFixed() {
			t.Errorf("Cloned node has different fixed property")
		}

		originalPrefix := originalNode.GetPrefix()
		clonedPrefix := optionNode.GetPrefix()
		if clonedPrefix.Format != originalPrefix.Format {
			t.Errorf("Cloned node has different prefix")
		}
	})

	t.Run("OptionTypeNodeSetFixed", func(t *testing.T) {
		// Create inner type (string)
		innerType := nodes.Utf8String()

		// Create option type node
		optionNode := nodes.NewOptionTypeNode(innerType)

		// Check initial fixed property
		if optionNode.GetFixed() {
			t.Error("Fixed property should be false initially")
		}

		// Set fixed property to true
		optionNode.SetFixed(true)

		// Check fixed property
		if !optionNode.GetFixed() {
			t.Error("Fixed property should be true after setting")
		}
	})
}
