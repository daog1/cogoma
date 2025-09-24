package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bytedance/sonic"
	nodes "github.com/daog1/cogoma/node_types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIDLIntegration tests the integration of IDL files with our node types
func TestIDLIntegration(t *testing.T) {
	// Get the test data directory
	projectRoot := "../../test_data"

	// Test cases for different IDL files
	testCases := []struct {
		name     string
		idlPath  string
		expected struct {
			programName string
			accountCnt  int
			instrCnt    int
		}
	}{
		{
			name:    "System Program",
			idlPath: filepath.Join(projectRoot, "system.json"),
			expected: struct {
				programName string
				accountCnt  int
				instrCnt    int
			}{
				programName: "system",
				accountCnt:  1,
				instrCnt:    13,
			},
		},
		{
			name:    "Token2022 Program",
			idlPath: filepath.Join(projectRoot, "token2022.json"),
			expected: struct {
				programName string
				accountCnt  int
				instrCnt    int
			}{
				programName: "token-2022",
				accountCnt:  3,
				instrCnt:    18, // Based on the partial content shown
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Read the IDL file
			data, err := os.ReadFile(tc.idlPath)
			require.NoError(t, err, "Failed to read IDL file: %s", tc.idlPath)

			// Parse the JSON using FromJSONNode method
			jsonRoot, err := sonic.Get(data)
			require.NoError(t, err, "Failed to parse IDL JSON: %s", tc.idlPath)

			rootNode, err := nodes.FromJSONRoot(&jsonRoot) // Create an empty RootNode

			require.NoError(t, err, "Failed to parse IDL JSON using FromJSONNode: %s", tc.idlPath)

			// Verify it's a rootNode by checking the kind
			assert.Equal(t, nodes.NodeKindRoot, rootNode.Kind(), "Expected rootNode kind")

			// Verify program exists
			assert.NotNil(t, rootNode.Program, "Program should not be nil")

			// Verify program name
			if rootNode.Program != nil {
				assert.Equal(t, tc.expected.programName, rootNode.Program.GetName(), "Unexpected program name")

				// Verify accounts count
				accounts := rootNode.Program.GetAccounts()
				assert.Equal(t, tc.expected.accountCnt, len(accounts), "Unexpected number of accounts")

				// Verify instructions count
				instructions := rootNode.Program.GetInstructions()
				assert.GreaterOrEqual(t, len(instructions), tc.expected.instrCnt, "Unexpected number of instructions")
			}

			t.Logf("Successfully parsed IDL file %s with program name: %s", tc.idlPath, rootNode.Program.GetName())
		})
	}
}
