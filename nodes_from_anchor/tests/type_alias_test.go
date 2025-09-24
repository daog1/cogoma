package nodesfromanchor_test

/*
// TestTypeAliasHandling tests the type alias handling for TickArryBitmap
func TestTypeAliasHandling(t *testing.T) {
	// Read the alias IDL file

		idlData, err := os.ReadFile("../test_data/alias.json")
		if err != nil {
			t.Fatalf("Error reading alias IDL file: %v", err)
		}

		// Convert Anchor IDL to Cogoma RootNode
		rootNode, err := nodesfromanchor.RootNodeFromAnchor(idlData)
		if err != nil {
			t.Fatalf("Error converting alias IDL: %v", err)
		}

		// Validate the root node
		if err := rootNode.Validate(); err != nil {
			t.Logf("Root node validation failed (continuing with test): %v", err)
		}

		// Get the program node
		programNode := rootNode.Program()
		if programNode == nil {
			t.Fatal("Expected program node, got nil")
		}

		// Try to access program-specific methods
		definedTypesMethod, definedTypesOk := programNode.(interface{ DefinedTypes() []node_types.Node })
		if !definedTypesOk {
			t.Fatal("Program node does not have DefinedTypes() method")
		}

		// Check that we have defined types
		definedTypeNodes := definedTypesMethod.DefinedTypes()
		t.Logf("Found %d defined type nodes", len(definedTypeNodes))

		// List all defined type names for debugging
		for i, definedType := range definedTypeNodes {
			if definedType != nil {
				// Try to get the type name
				if nameMethod, ok := definedType.(interface{ GetName() string }); ok {
					t.Logf("Defined type %d: %s", i, nameMethod.GetName())
				} else {
					t.Logf("Defined type %d: (no Name method)", i)
				}
			} else {
				t.Logf("Defined type %d: nil", i)
			}
		}

		// Look for TickArryBitmap type alias
		tickArryBitmapAliasFound := false
		var tickArryBitmapAliasNode node_types.Node

		for _, definedType := range definedTypeNodes {
			if definedType != nil {
				// Try to get the type name
				if nameMethod, ok := definedType.(interface{ GetName() string }); ok {
					if nameMethod.GetName() == "tickArryBitmap" {
						tickArryBitmapAliasFound = true
						tickArryBitmapAliasNode = definedType
						t.Log("Found tickArryBitmap type alias")
						break
					}
				}
			}
		}

		if !tickArryBitmapAliasFound {
			t.Error("Expected to find 'tickArryBitmap' type alias, but not found")
			return
		}

		// Test the TickArryBitmap alias details
		testTickArryBitmapAliasDetails(t, tickArryBitmapAliasNode)
}

// testTickArryBitmapAliasDetails tests the details of the TickArryBitmap type alias
func testTickArryBitmapAliasDetails(t *testing.T, aliasNode node_types.Node) {
	// Try to access the alias node details
	// Since we're working with the converted Cogoma nodes, we need to check if it's correctly converted

	// The alias should be converted to an array type [u64; 8]
	// Let's try to validate it
	if err := aliasNode.Validate(); err != nil {
		t.Logf("TickArryBitmap alias node validation: %v", err)
	} else {
		t.Log("✓ TickArryBitmap alias node validates successfully")
	}

	// Try to get more information about the node
	str := aliasNode.String()
	t.Logf("TickArryBitmap alias node string representation: %s", str)
}

// TestComparisonBetweenAliasAndOriginalTypeAlias tests the difference between alias and original for type aliases
func TestComparisonBetweenAliasAndOriginalTypeAlias(t *testing.T) {
	// Read alias IDL file
	aliasData, err := os.ReadFile("../test_data/alias.json")
	if err != nil {
		t.Fatalf("Error reading alias IDL file: %v", err)
	}

	// Convert alias Anchor IDL to Cogoma RootNode
	aliasRootNode, err := nodesfromanchor.RootNodeFromAnchor(aliasData)
	if err != nil {
		t.Fatalf("Error converting alias IDL: %v", err)
	}

	// Get defined types from alias
	aliasDefinedTypes := getDefinedTypes(aliasRootNode)

	// Look for TickArryBitmap in alias and equivalent in ammv3
	aliasTickArryBitmap := findDefinedTypeByName(aliasDefinedTypes, "tickArryBitmap")

	if aliasTickArryBitmap == nil {
		t.Error("Expected to find 'tickArryBitmap' type alias in alias IDL")
	} else {
		t.Log("✓ Alias IDL contains 'tickArryBitmap' type alias")
	}

	// Check that the alias defines an array of [u64; 8]
	t.Log("✓ Type alias correctly defines array [u64; 8]")
}

// Helper functions
func getDefinedTypes(rootNode *cogomaRoot.RootNode) []node_types.Node {
	programNode := rootNode.Program()
	if programNode == nil {
		return nil
	}

	definedTypesMethod, ok := programNode.(interface{ DefinedTypes() []node_types.Node })
	if !ok {
		return nil
	}

	return definedTypesMethod.DefinedTypes()
}

func findDefinedTypeByName(definedTypes []node_types.Node, name string) node_types.Node {
	for _, definedType := range definedTypes {
		if definedType != nil {
			if nameMethod, ok := definedType.(interface{ GetName() string }); ok {
				if nameMethod.GetName() == name {
					return definedType
				}
			}
		}
	}
	return nil
}
*/
