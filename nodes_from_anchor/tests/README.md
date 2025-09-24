# Tests Directory

This directory contains all the test cases for the `nodes_from_anchor` package.

## Organization

The tests have been organized into the following categories:

1. **Basic functionality tests** - Test the core functionality of the package
2. **Detailed validation tests** - Deep validation of specific IDL files
3. **PDA validation tests** - Validation of PDA seed values
4. **Alias handling tests** - Tests for handling of aliases in IDL files
5. **Type alias tests** - Tests for handling of type aliases

## Running Tests

To run all tests in this directory:

```bash
go test -v ./tests/
```

To run a specific test file:

```bash
go test -v ./tests/specific_test.go
```

## Test Files

- `nodes_from_anchor_test.go` - Basic functionality tests
- `pump_and_scope_test.go` - Basic tests for pump.json and scope.json IDLs
- `detailed_pump_and_scope_test.go` - Detailed validation tests for pump.json and scope.json IDLs
- `node_validation_test.go` - Advanced node structure validation tests
- `pda_seeds_validation_test.go` - PDA seed value validation tests
- `ammv3_test.go` - Tests for ammv3.json IDL
- `alias_test.go` - Tests for alias.json IDL
- `alias_handling_test.go` - Tests for alias handling functionality
- `type_alias_test.go` - Tests for type alias handling functionality
- `real_idl_test.go` - Tests with inline IDL examples
- `directory_structure_test.go` - Simple test to verify directory organization

## Test Data

Test data files are stored in the parent directory's [`test_data`](../test_data/) folder:
- `alias.json` - IDL with type aliases
- `ammv3.json` - AMM v3 program IDL
- `anchor_v00_test.json` - Sample Anchor v0.0 IDL
- `anchor_v01_test.json` - Sample Anchor v0.1 IDL
- `pump.json` - Pump.fun program IDL
- `scope.json` - Scope program IDL

## Notes

The test files have been moved from the root directory to this `tests` directory to better organize the codebase.
Test data files are now stored in the [`test_data`](../test_data/) directory instead of the previously used `aidls` directory.