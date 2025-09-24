package test

import (
	"strings"
	"testing"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// TestProgramIdDynamicName tests that program_id.py uses dynamic program address name instead of hardcoded JUPITER_PROGRAM_ADDRESS
func TestProgramIdDynamicName(t *testing.T) {
	// Create a program node with a specific name
	programNode := &node_types.ConcreteProgramNode{
		Name:         "test_program",
		PublicKey:    "Test11111111111111111111111111111112",
		Accounts:     []node_types.AccountNode{},
		Instructions: []node_types.InstructionNode{},
		DefinedTypes: []node_types.DefinedTypeNode{},
		Pdas:         []node_types.PdaNode{},
		Errors:       []node_types.ErrorNode{},
	}

	// Create render options
	options := &common.RenderOptions{}

	// Create render visitor
	visitor := visitors.NewRenderVisitor(options, zap.NewNop())

	// Visit the program node
	renderMap := visitor.VisitProgram(programNode)
	fileRenderMap := renderMap.(*visitors.FileRenderMap)

	// Check if program_id.py was generated
	programIdContent := fileRenderMap.Get("program_id.py")
	if programIdContent == "" {
		t.Fatal("program_id.py was not generated")
	}

	// Check that it does NOT contain hardcoded program address names
	if strings.Contains(programIdContent, "JUPITER_PROGRAM_ADDRESS") {
		t.Errorf("program_id.py still contains hardcoded JUPITER_PROGRAM_ADDRESS: %s", programIdContent)
	}
	if strings.Contains(programIdContent, "SYSTEM_PROGRAM_ADDRESS") && !strings.Contains(programIdContent, "TEST_PROGRAM_PROGRAM_ADDRESS") {
		t.Errorf("program_id.py contains SYSTEM_PROGRAM_ADDRESS but should be dynamic: %s", programIdContent)
	}

	// Check that it contains the dynamic name TEST_PROGRAM_PROGRAM_ADDRESS
	expectedName := "TEST_PROGRAM_PROGRAM_ADDRESS"
	if !strings.Contains(programIdContent, expectedName) {
		t.Errorf("program_id.py does not contain expected dynamic name %s. Content: %s", expectedName, programIdContent)
	}

	// Check that it uses Pubkey.from_string with some value (not hardcoded JUPITER)
	if !strings.Contains(programIdContent, "Pubkey.from_string(") {
		t.Errorf("program_id.py does not contain Pubkey.from_string call. Content: %s", programIdContent)
	}
}

// TestProgramIdDifferentPrograms tests that different program names generate different address names
func TestProgramIdDifferentPrograms(t *testing.T) {
	testCases := []struct {
		programName string
		expectedVar string
	}{
		{"my_program", "MY_PROGRAM_PROGRAM_ADDRESS"},
		{"AnotherProgram", "ANOTHERPROGRAM_PROGRAM_ADDRESS"},
		{"test-program", "TEST-PROGRAM_PROGRAM_ADDRESS"},
	}

	for _, tc := range testCases {
		t.Run(tc.programName, func(t *testing.T) {
			// Create a program node
			programNode := &node_types.ConcreteProgramNode{
				Name:         tc.programName,
				PublicKey:    "Test11111111111111111111111111111112",
				Accounts:     []node_types.AccountNode{},
				Instructions: []node_types.InstructionNode{},
				DefinedTypes: []node_types.DefinedTypeNode{},
				Pdas:         []node_types.PdaNode{},
				Errors:       []node_types.ErrorNode{},
			}

			// Create render visitor
			options := &common.RenderOptions{}
			visitor := visitors.NewRenderVisitor(options, zap.NewNop())

			// Visit the program node
			renderMap := visitor.VisitProgram(programNode)
			fileRenderMap := renderMap.(*visitors.FileRenderMap)

			// Check the generated content
			programIdContent := fileRenderMap.Get("program_id.py")

			// Should contain the expected variable name
			if !strings.Contains(programIdContent, tc.expectedVar) {
				t.Errorf("Expected variable %s not found in generated content: %s", tc.expectedVar, programIdContent)
			}

			// Should NOT contain hardcoded program address names
			if strings.Contains(programIdContent, "JUPITER_PROGRAM_ADDRESS") {
				t.Errorf("Generated content still contains hardcoded JUPITER_PROGRAM_ADDRESS: %s", programIdContent)
			}
			if strings.Contains(programIdContent, "SYSTEM_PROGRAM_ADDRESS") && !strings.Contains(programIdContent, tc.expectedVar) {
				t.Errorf("Generated content contains SYSTEM_PROGRAM_ADDRESS but should be %s: %s", tc.expectedVar, programIdContent)
			}
		})
	}
}
