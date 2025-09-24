package test

import (
	"strings"
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// TestSimpleAccount tests basic account rendering
func TestSimpleAccount(t *testing.T) {
	// Create a simple account node
	accountNode := node_types.Account("simpleAccount", node_types.Struct(
		node_types.Field("value", node_types.U32()),
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the account node
	renderMap := visitor.VisitAccount(accountNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("accounts/simpleAccount.py")
	t.Logf("Generated content:\n%s", content)

	// Check that it uses SYSTEM_PROGRAM_ADDRESS as default
	if !strings.Contains(content, "from ..program_id import SYSTEM_PROGRAM_ADDRESS") {
		t.Errorf("Generated account should import SYSTEM_PROGRAM_ADDRESS as default")
	}
}

// TestAccountConstantDiscriminators tests account with constant discriminators
func TestAccountConstantDiscriminators(t *testing.T) {
	// Create account with constant discriminators
	accountNode := node_types.Account("myAccount", node_types.Struct())
	accountNode.AddDiscriminator(node_types.NewConstantDiscriminatorNode(
		*node_types.ConstDisc([]byte{0x11, 0x11}),
		0,
	))
	accountNode.AddDiscriminator(node_types.NewConstantDiscriminatorNode(
		*node_types.ConstDisc([]byte{0x22, 0x22}),
		2,
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Set a default program node for testing
	programNode := &node_types.ConcreteProgramNode{
		Name:         "myProgram",
		PublicKey:    "1111",
		Accounts:     []node_types.AccountNode{accountNode},
		Instructions: []node_types.InstructionNode{},
		DefinedTypes: []node_types.DefinedTypeNode{},
		Pdas:         []node_types.PdaNode{},
		Errors:       []node_types.ErrorNode{},
	}
	visitor.SetProgramNode(programNode)

	// Visit the account node
	renderMap := visitor.VisitAccount(accountNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Check if account file was generated
	content := fileRenderMap.Get("accounts/myAccount.py")
	if content == "" {
		t.Fatal("myAccount.py was not generated")
	}

	t.Logf("Generated content:\n%s", content)

	// Check for discriminator constants
	if !strings.Contains(content, "discriminator_0: typing.ClassVar = b\"\\x11\\x11\"") {
		t.Errorf("Generated content should contain discriminator_0 constant. Content: %s", content)
	}
	if !strings.Contains(content, "discriminator_2: typing.ClassVar = b\"\\x22\\x22\"") {
		t.Errorf("Generated content should contain discriminator_2 constant. Content: %s", content)
	}

	// Check for discriminator check expression
	if !strings.Contains(content, "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator_0+cls.discriminator_2:") {
		t.Errorf("Generated content should contain discriminator check expression. Content: %s", content)
	}

	// Check that it uses the dynamic program address
	if !strings.Contains(content, "from ..program_id import MYPROGRAM_PROGRAM_ADDRESS") {
		t.Errorf("Generated content should import MYPROGRAM_PROGRAM_ADDRESS. Content: %s", content)
	}

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test discriminator constants
	t.Run("DiscriminatorConstants", func(t *testing.T) {
		// Check for layout
		if err := validator.Contains("accounts/myAccount.py", "layout: typing.ClassVar = borsh.CStruct("); err != nil {
			t.Error(err)
		}

		// Check for discriminator constants
		if err := validator.Contains("accounts/myAccount.py", "discriminator_0: typing.ClassVar = b\"\\x11\\x11\""); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("accounts/myAccount.py", "discriminator_2: typing.ClassVar = b\"\\x22\\x22\""); err != nil {
			t.Error(err)
		}

		// Check for combined discriminator check
		if err := validator.Contains("accounts/myAccount.py", "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator_0+cls.discriminator_2:"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("accounts/myAccount.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestAccountWithDefinedTypeLinkAsDiscriminator tests account with defined type link as discriminator
// TODO: Implement when program context is available

// TestConstantsForAccountFieldDiscriminators tests constants for account field discriminators
func TestConstantsForAccountFieldDiscriminators(t *testing.T) {
	// Create account with field discriminator
	dataStruct := node_types.Struct(
		node_types.Field("myDiscriminator", node_types.U64()),
	)
	accountNode := node_types.Account("myAccount", dataStruct)

	// Add default value to field
	dataStruct.Fields[0].DefaultValue = node_types.U64Val(42)

	// Add discriminator
	accountNode.AddDiscriminator(node_types.NewFieldDiscriminatorNode("myDiscriminator", 0))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the account node
	renderMap := visitor.VisitAccount(accountNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("accounts/myAccount.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test discriminator constant
	t.Run("DiscriminatorConstant", func(t *testing.T) {
		// Check for discriminator constant
		if err := validator.Contains("accounts/myAccount.py", "myDiscriminator: typing.ClassVar = b\"\\x2a\\x00\\x00\\x00\\x00\\x00\\x00\\x00\""); err != nil {
			t.Error(err)
		}

		// Check for discriminator check
		if err := validator.Contains("accounts/myAccount.py", "if data[:cls.DISCRIMINATOR_SIZE] != cls.myDiscriminator:"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("accounts/myAccount.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestConstantsForAccountConstantDiscriminators tests constants for account constant discriminators
func TestConstantsForAccountConstantDiscriminators(t *testing.T) {
	// Create account with constant discriminators
	accountNode := node_types.Account("myAccount", node_types.Struct())
	accountNode.AddDiscriminator(node_types.NewConstantDiscriminatorNode(
		*node_types.ConstDisc([]byte{0x11, 0x11}),
		0,
	))
	accountNode.AddDiscriminator(node_types.NewConstantDiscriminatorNode(
		*node_types.ConstDisc([]byte{0x22, 0x22}),
		2,
	))

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the account node
	renderMap := visitor.VisitAccount(accountNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print generated content
	content := fileRenderMap.Get("accounts/myAccount.py")
	t.Logf("Generated content:\n%s", content)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test discriminator constants
	t.Run("DiscriminatorConstants", func(t *testing.T) {
		// Check for layout
		if err := validator.Contains("accounts/myAccount.py", "layout: typing.ClassVar = borsh.CStruct("); err != nil {
			t.Error(err)
		}

		// Check for discriminator constants
		if err := validator.Contains("accounts/myAccount.py", "discriminator_0: typing.ClassVar = b\"\\x11\\x11\""); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("accounts/myAccount.py", "discriminator_2: typing.ClassVar = b\"\\x22\\x22\""); err != nil {
			t.Error(err)
		}

		// Check for combined discriminator check
		if err := validator.Contains("accounts/myAccount.py", "if data[:cls.DISCRIMINATOR_SIZE] != cls.discriminator_0+cls.discriminator_2:"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("accounts/myAccount.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestU32ForAccountFieldDiscriminators tests u32 for account field discriminators
func TestU32ForAccountFieldDiscriminators(t *testing.T) {
	// Create account with u32 field
	dataStruct := node_types.Struct(
		node_types.Field("value", node_types.U32()),
	)
	accountNode := node_types.Account("counter", dataStruct)

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the account node
	renderMap := visitor.VisitAccount(accountNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test borsh type
	t.Run("BorshType", func(t *testing.T) {
		// Check for borsh.U32
		if err := validator.Contains("accounts/counter.py", "\"value\" / borsh.U32"); err != nil {
			t.Error(err)
		}

		// Check for value type
		if err := validator.Contains("accounts/counter.py", "value: int"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("accounts/counter.py"); err != nil {
			t.Error(err)
		}
	})
}
