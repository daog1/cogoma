package test

import (
	"strings"
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// TestDynamicIxDiscriminators tests discriminators from dynamic_ix.json IDL
func TestDynamicIxDiscriminators(t *testing.T) {
	// This test uses the dynamic_ix.json IDL which has accounts with discriminators of different lengths
	// MyAccount: discriminator [1] (1 byte)
	// MyAccount2: discriminator [2, 3] (2 bytes)
	// MyAccount3: discriminator [3, 0] (2 bytes)

	// Create account nodes with discriminators (following nodes_from_anchor approach)
	// MyAccount: discriminator [1] (1 byte)
	discriminatorType1 := node_types.NewArrayTypeNode(
		node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian),
		node_types.NewFixedCountNode(1),
	)
	discriminatorField1 := node_types.NewStructFieldTypeNode("discriminator", discriminatorType1)
	discriminatorField1.DefaultValue = node_types.NewBytesValueNodeFromBytes([]byte{1}, node_types.NewBytesTypeNode())

	myAccount := node_types.NewConcreteAccountNode("myAccount", node_types.NewStructTypeNode(
		discriminatorField1,
		node_types.NewStructFieldTypeNode("field", node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian)),
	))
	myAccount.AddDiscriminator(node_types.NewFieldDiscriminatorNode("discriminator", 0))

	// MyAccount2: discriminator [2, 3] (2 bytes)
	discriminatorType2 := node_types.NewArrayTypeNode(
		node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian),
		node_types.NewFixedCountNode(2),
	)
	discriminatorField2 := node_types.NewStructFieldTypeNode("discriminator", discriminatorType2)
	discriminatorField2.DefaultValue = node_types.NewBytesValueNodeFromBytes([]byte{2, 3}, node_types.NewBytesTypeNode())

	myAccount2 := node_types.NewConcreteAccountNode("myAccount2", node_types.NewStructTypeNode(
		discriminatorField2,
		node_types.NewStructFieldTypeNode("field", node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian)),
	))
	myAccount2.AddDiscriminator(node_types.NewFieldDiscriminatorNode("discriminator", 0))

	// MyAccount3: discriminator [3, 0] (2 bytes)
	discriminatorType3 := node_types.NewArrayTypeNode(
		node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian),
		node_types.NewFixedCountNode(2),
	)
	discriminatorField3 := node_types.NewStructFieldTypeNode("discriminator", discriminatorType3)
	discriminatorField3.DefaultValue = node_types.NewBytesValueNodeFromBytes([]byte{3, 0}, node_types.NewBytesTypeNode())

	myAccount3 := node_types.NewConcreteAccountNode("myAccount3", node_types.NewStructTypeNode(
		discriminatorField3,
		node_types.NewStructFieldTypeNode("field", node_types.NewNumberTypeNode(node_types.NumberFormatU8, node_types.EndiannessLittleEndian)),
	))
	myAccount3.AddDiscriminator(node_types.NewFieldDiscriminatorNode("discriminator", 0))

	// Create program node
	programNode := &node_types.ConcreteProgramNode{
		Name:         "dynamic_ix",
		PublicKey:    "Bp9S9w7EBS42rpjqS1YVQmuzxHwtWsY2Toy51Mht8Nmg",
		Accounts:     []node_types.AccountNode{myAccount, myAccount2, myAccount3},
		Instructions: []node_types.InstructionNode{},
		DefinedTypes: []node_types.DefinedTypeNode{},
		Pdas:         []node_types.PdaNode{},
		Errors:       []node_types.ErrorNode{},
	}

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())
	visitor.SetProgramNode(programNode)

	// Test MyAccount (1 byte discriminator)
	t.Run("MyAccount_1ByteDiscriminator", func(t *testing.T) {
		renderMap := visitor.VisitAccount(myAccount)
		fileRenderMap := renderMap.(*visitors.FileRenderMap)

		content := fileRenderMap.Get("accounts/myAccount.py")
		if content == "" {
			t.Fatal("myAccount.py was not generated")
		}

		// Check for discriminator size
		if !strings.Contains(content, "DISCRIMINATOR_SIZE: int = 1") {
			t.Errorf("Generated content should contain DISCRIMINATOR_SIZE: int = 1. Content: %s", content)
		}

		// Check for discriminator constant
		if !strings.Contains(content, "discriminator: typing.ClassVar = b\"\\x01\"") {
			t.Errorf("Generated content should contain discriminator constant. Content: %s", content)
		}

		// Check for discriminator check
		if !strings.Contains(content, "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator:") {
			t.Errorf("Generated content should contain discriminator check. Content: %s", content)
		}
	})

	// Test MyAccount2 (2 byte discriminator)
	t.Run("MyAccount2_2ByteDiscriminator", func(t *testing.T) {
		renderMap := visitor.VisitAccount(myAccount2)
		fileRenderMap := renderMap.(*visitors.FileRenderMap)

		content := fileRenderMap.Get("accounts/myAccount2.py")
		if content == "" {
			t.Fatal("myAccount2.py was not generated")
		}

		// Check for discriminator size
		if !strings.Contains(content, "DISCRIMINATOR_SIZE: int = 2") {
			t.Errorf("Generated content should contain DISCRIMINATOR_SIZE: int = 2. Content: %s", content)
		}

		// Check for discriminator constant
		if !strings.Contains(content, "discriminator: typing.ClassVar = b\"\\x02\\x03\"") {
			t.Errorf("Generated content should contain discriminator constant. Content: %s", content)
		}

		// Check for discriminator check
		if !strings.Contains(content, "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator:") {
			t.Errorf("Generated content should contain discriminator check. Content: %s", content)
		}
	})

	// Test MyAccount3 (2 byte discriminator)
	t.Run("MyAccount3_2ByteDiscriminator", func(t *testing.T) {
		renderMap := visitor.VisitAccount(myAccount3)
		fileRenderMap := renderMap.(*visitors.FileRenderMap)

		content := fileRenderMap.Get("accounts/myAccount3.py")
		if content == "" {
			t.Fatal("myAccount3.py was not generated")
		}

		// Check for discriminator size
		if !strings.Contains(content, "DISCRIMINATOR_SIZE: int = 2") {
			t.Errorf("Generated content should contain DISCRIMINATOR_SIZE: int = 2. Content: %s", content)
		}

		// Check for discriminator constant
		if !strings.Contains(content, "discriminator: typing.ClassVar = b\"\\x03\\x00\"") {
			t.Errorf("Generated content should contain discriminator constant. Content: %s", content)
		}

		// Check for discriminator check
		if !strings.Contains(content, "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator:") {
			t.Errorf("Generated content should contain discriminator check. Content: %s", content)
		}
	})
}
