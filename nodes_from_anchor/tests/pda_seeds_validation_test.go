package nodesfromanchor_test

import (
	"encoding/json"
	"os"
	"testing"
)

// TestPdaSeedsValidation tests the specific values of PDA seeds in the pump.json IDL
func TestPdaSeedsValidation(t *testing.T) {
	// Read the pump IDL file
	idlData, err := os.ReadFile("../test_data/pump.json")
	if err != nil {
		t.Fatalf("Error reading pump IDL file: %v", err)
	}

	// Parse the raw IDL to access detailed PDA seed information
	var rawIdl map[string]interface{}
	if err := json.Unmarshal(idlData, &rawIdl); err != nil {
		t.Fatalf("Error parsing pump IDL file: %v", err)
	}

	// Verify instructions exist
	instructions, ok := rawIdl["instructions"].([]interface{})
	if !ok {
		t.Fatal("Expected instructions to be an array")
	}

	// Find the "buy" instruction
	var buyInstruction map[string]interface{}
	for _, instruction := range instructions {
		if instrMap, ok := instruction.(map[string]interface{}); ok {
			if name, ok := instrMap["name"].(string); ok && name == "buy" {
				buyInstruction = instrMap
				break
			}
		}
	}

	if buyInstruction == nil {
		t.Fatal("Expected to find 'buy' instruction")
	}

	// Get accounts from the buy instruction
	accounts, ok := buyInstruction["accounts"].([]interface{})
	if !ok {
		t.Fatal("Expected buy instruction accounts to be an array")
	}

	// Test specific PDA seeds for different accounts
	testGlobalAccountPdaSeeds(t, accounts)
	testBondingCurveAccountPdaSeeds(t, accounts)
	testCreatorVaultAccountPdaSeeds(t, accounts)
	testAssociatedBondingCurveAccountPdaSeeds(t, accounts)
	testEventAuthorityAccountPdaSeeds(t, accounts)
}

// testGlobalAccountPdaSeeds tests the PDA seeds for the "global" account
func testGlobalAccountPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "global" account
	var globalAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "global" {
				globalAccount = accMap
				break
			}
		}
	}

	if globalAccount == nil {
		t.Error("Expected to find 'global' account")
		return
	}

	// Verify the global account has PDA information
	pda, ok := globalAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected global account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 1 seed
	if len(seeds) != 1 {
		t.Errorf("Expected 1 seed for global account PDA, got %d", len(seeds))
		return
	}

	// Verify the seed is a constant seed with value [103, 108, 111, 98, 97, 108] ("global")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{103, 108, 111, 98, 97, 108} // "global" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected seed value to be an array")
				}
			} else {
				t.Errorf("Expected seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected seed to be a map")
		}
	}
}

// testBondingCurveAccountPdaSeeds tests the PDA seeds for the "bondingCurve" account
func testBondingCurveAccountPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "bondingCurve" account
	var bondingCurveAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "bondingCurve" {
				bondingCurveAccount = accMap
				break
			}
		}
	}

	if bondingCurveAccount == nil {
		t.Error("Expected to find 'bondingCurve' account")
		return
	}

	// Verify the bondingCurve account has PDA information
	pda, ok := bondingCurveAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected bondingCurve account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 2 seeds
	if len(seeds) != 2 {
		t.Errorf("Expected 2 seeds for bondingCurve account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is a constant seed with value [98, 111, 110, 100, 105, 110, 103, 45, 99, 117, 114, 118, 101] ("bonding-curve")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{98, 111, 110, 100, 105, 110, 103, 45, 99, 117, 114, 118, 101} // "bonding-curve" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected first seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected first seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected first seed value to be an array")
				}
			} else {
				t.Errorf("Expected first seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}

	// Verify the second seed is an account seed with path "mint"
	if len(seeds) > 1 {
		if seedMap, ok := seeds[1].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "account" {
				if path, ok := seedMap["path"].(string); ok && path != "mint" {
					t.Errorf("Expected second seed path 'mint', got '%s'", path)
				} else if !ok {
					t.Error("Expected second seed path to be a string")
				}
			} else {
				t.Errorf("Expected second seed kind 'account', got '%s'", kind)
			}
		} else {
			t.Error("Expected second seed to be a map")
		}
	}
}

// testCreatorVaultAccountPdaSeeds tests the PDA seeds for the "creatorVault" account
func testCreatorVaultAccountPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "creatorVault" account
	var creatorVaultAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "creatorVault" {
				creatorVaultAccount = accMap
				break
			}
		}
	}

	if creatorVaultAccount == nil {
		t.Error("Expected to find 'creatorVault' account")
		return
	}

	// Verify the creatorVault account has PDA information
	pda, ok := creatorVaultAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected creatorVault account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 2 seeds
	if len(seeds) != 2 {
		t.Errorf("Expected 2 seeds for creatorVault account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is a constant seed with value [99, 114, 101, 97, 116, 111, 114, 45, 118, 97, 117, 108, 116] ("creator-vault")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{99, 114, 101, 97, 116, 111, 114, 45, 118, 97, 117, 108, 116} // "creator-vault" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected first seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected first seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected first seed value to be an array")
				}
			} else {
				t.Errorf("Expected first seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}

	// Verify the second seed is an account seed with path "bondingCurve.creator" and account "bondingCurve"
	if len(seeds) > 1 {
		if seedMap, ok := seeds[1].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "account" {
				if path, ok := seedMap["path"].(string); ok && path != "bondingCurve.creator" {
					t.Errorf("Expected second seed path 'bondingCurve.creator', got '%s'", path)
				} else if !ok {
					t.Error("Expected second seed path to be a string")
				}
				
				if account, ok := seedMap["account"].(string); ok && account != "bondingCurve" {
					t.Errorf("Expected second seed account 'bondingCurve', got '%s'", account)
				} else if !ok && account != "" {
					t.Error("Expected second seed account to be a string")
				}
			} else {
				t.Errorf("Expected second seed kind 'account', got '%s'", kind)
			}
		} else {
			t.Error("Expected second seed to be a map")
		}
	}
}

// testAssociatedBondingCurveAccountPdaSeeds tests the PDA seeds for the "associatedBondingCurve" account
func testAssociatedBondingCurveAccountPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "associatedBondingCurve" account
	var associatedBondingCurveAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "associatedBondingCurve" {
				associatedBondingCurveAccount = accMap
				break
			}
		}
	}

	if associatedBondingCurveAccount == nil {
		t.Error("Expected to find 'associatedBondingCurve' account")
		return
	}

	// Verify the associatedBondingCurve account has PDA information
	pda, ok := associatedBondingCurveAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected associatedBondingCurve account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 3 seeds
	if len(seeds) != 3 {
		t.Errorf("Expected 3 seeds for associatedBondingCurve account PDA, got %d", len(seeds))
		return
	}

	// Verify the first seed is an account seed with path "bondingCurve"
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "account" {
				if path, ok := seedMap["path"].(string); ok && path != "bondingCurve" {
					t.Errorf("Expected first seed path 'bondingCurve', got '%s'", path)
				} else if !ok {
					t.Error("Expected first seed path to be a string")
				}
			} else {
				t.Errorf("Expected first seed kind 'account', got '%s'", kind)
			}
		} else {
			t.Error("Expected first seed to be a map")
		}
	}

	// Verify the second seed is a constant seed
	if len(seeds) > 1 {
		if seedMap, ok := seeds[1].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					// This is a long constant value, just check it exists
					if len(value) == 0 {
						t.Error("Expected second seed value to be non-empty")
					}
				} else {
					t.Error("Expected second seed value to be an array")
				}
			} else {
				t.Errorf("Expected second seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected second seed to be a map")
		}
	}

	// Verify the third seed is an account seed with path "mint"
	if len(seeds) > 2 {
		if seedMap, ok := seeds[2].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "account" {
				if path, ok := seedMap["path"].(string); ok && path != "mint" {
					t.Errorf("Expected third seed path 'mint', got '%s'", path)
				} else if !ok {
					t.Error("Expected third seed path to be a string")
				}
			} else {
				t.Errorf("Expected third seed kind 'account', got '%s'", kind)
			}
		} else {
			t.Error("Expected third seed to be a map")
		}
	}
}

// testEventAuthorityAccountPdaSeeds tests the PDA seeds for the "eventAuthority" account
func testEventAuthorityAccountPdaSeeds(t *testing.T, accounts []interface{}) {
	// Find the "eventAuthority" account
	var eventAuthorityAccount map[string]interface{}
	for _, account := range accounts {
		if accMap, ok := account.(map[string]interface{}); ok {
			if name, ok := accMap["name"].(string); ok && name == "eventAuthority" {
				eventAuthorityAccount = accMap
				break
			}
		}
	}

	if eventAuthorityAccount == nil {
		t.Error("Expected to find 'eventAuthority' account")
		return
	}

	// Verify the eventAuthority account has PDA information
	pda, ok := eventAuthorityAccount["pda"].(map[string]interface{})
	if !ok {
		t.Error("Expected eventAuthority account to have PDA information")
		return
	}

	// Verify PDA seeds
	seeds, ok := pda["seeds"].([]interface{})
	if !ok {
		t.Error("Expected PDA seeds to be an array")
		return
	}

	// Should have 1 seed
	if len(seeds) != 1 {
		t.Errorf("Expected 1 seed for eventAuthority account PDA, got %d", len(seeds))
		return
	}

	// Verify the seed is a constant seed with value [95, 95, 101, 118, 101, 110, 116, 95, 97, 117, 116, 104, 111, 114, 105, 116, 121] ("__event_authority")
	if len(seeds) > 0 {
		if seedMap, ok := seeds[0].(map[string]interface{}); ok {
			if kind, ok := seedMap["kind"].(string); ok && kind == "const" {
				if value, ok := seedMap["value"].([]interface{}); ok {
					expected := []int{95, 95, 101, 118, 101, 110, 116, 95, 97, 117, 116, 104, 111, 114, 105, 116, 121} // "__event_authority" in ASCII
					if len(value) == len(expected) {
						match := true
						for i, v := range value {
							if vInt, ok := v.(float64); !ok || int(vInt) != expected[i] {
								match = false
								break
							}
						}
						if !match {
							t.Errorf("Expected seed value %v, got %v", expected, value)
						}
					} else {
						t.Errorf("Expected seed value length %d, got %d", len(expected), len(value))
					}
				} else {
					t.Error("Expected seed value to be an array")
				}
			} else {
				t.Errorf("Expected seed kind 'const', got '%s'", kind)
			}
		} else {
			t.Error("Expected seed to be a map")
		}
	}
}