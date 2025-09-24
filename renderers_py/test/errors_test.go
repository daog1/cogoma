package test

import (
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// TestErrorRendering tests error rendering functionality
func TestErrorRendering(t *testing.T) {
	// Create error nodes
	errorNode := node_types.NewConcreteErrorNode("TestError", 6000, "This is a test error")

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the error node
	renderMap := visitor.VisitError(errorNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test error rendering
	t.Run("ErrorClass", func(t *testing.T) {
		// Check for class definition
		if err := validator.HasClass("errors/TestError.py", "TestError"); err != nil {
			t.Error(err)
		}

		// Check for inheritance from ProgramError
		if err := validator.Contains("errors/TestError.py", "(ProgramError)"); err != nil {
			t.Error(err)
		}

		// Check for error code
		if err := validator.Contains("errors/TestError.py", "code = 6000"); err != nil {
			t.Error(err)
		}

		// Check for error message
		if err := validator.Contains("errors/TestError.py", "message = \"This is a test error\""); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("errors/TestError.py"); err != nil {
			t.Error(err)
		}
	})
}

// TestCombinedErrorsRendering tests combined errors rendering for a program
func TestCombinedErrorsRendering(t *testing.T) {
	// Create error nodes
	error1 := node_types.NewConcreteErrorNode("InvalidInstruction", 6000, "Invalid instruction")
	error2 := node_types.NewConcreteErrorNode("InvalidProgram", 7000, "Invalid program")

	// Create a program node with errors
	programNode := node_types.NewConcreteProgramNode("splToken", "TokenkegQfeZyiNwAJbNbGKPFXCWuBvf9Ss623VQ5DA", node_types.ProgramVersion("1.0.0"))
	programNode.Errors = []node_types.ErrorNode{error1, error2}

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the program node
	renderMap := visitor.VisitProgram(programNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Debug: print all files in render map
	t.Logf("Generated files: %v", fileRenderMap.Keys())

	// Create validator
	validator := NewPythonCodeValidator(fileRenderMap)
	defer validator.Cleanup()

	// Test combined errors rendering
	t.Run("RendersErrorCodes", func(t *testing.T) {
		// Check for error code mappings
		if err := validator.Contains("errors/splToken.py", "6000: InvalidInstruction(),"); err != nil {
			t.Error(err)
		}
		if err := validator.Contains("errors/splToken.py", "7000: InvalidProgram(),"); err != nil {
			t.Error(err)
		}
	})

	t.Run("RendersErrorClasses", func(t *testing.T) {
		// Check for error classes
		if err := validator.HasClass("errors/splToken.py", "InvalidInstruction"); err != nil {
			t.Error(err)
		}
		if err := validator.HasClass("errors/splToken.py", "InvalidProgram"); err != nil {
			t.Error(err)
		}
	})

	t.Run("PythonSyntax", func(t *testing.T) {
		// Check Python syntax
		if err := validator.IsValidPython("errors/splToken.py"); err != nil {
			t.Error(err)
		}
	})
}
