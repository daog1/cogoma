# Nodes from Anchor

This package provides functionality to convert Anchor IDLs (Interface Definition Language) to Cogoma nodes.

## Features

- Support for Anchor IDL v0.0 and v0.1
- Conversion of all major node types:
  - Root nodes
  - Program nodes
  - Account nodes
  - Instruction nodes
  - Type nodes (structs, enums, arrays, options, etc.)
  - Error nodes
  - PDA nodes
- Automatic version detection (v0.0 vs v0.1)
- Integration with Cogoma node types

## Installation

```bash
go get github.com/daog1/cogoma/nodes_from_anchor
```

## Usage

```go
package main

import (
    "fmt"
    
    "github.com/daog1/cogoma/nodes_from_anchor"
)

func main() {
    // Example Anchor IDL (v0.1)
    idl := []byte(`{
        "version": "0.1.0",
        "name": "my_program",
        "instructions": [
            {
                "name": "initialize",
                "accounts": [],
                "args": [
                    {
                        "name": "value",
                        "type": "u64"
                    }
                ]
            }
        ],
        "metadata": {
            "name": "my_program",
            "version": "0.1.0",
            "spec": "0.1.0"
        },
        "address": "program1234567890123456789012345678901234567890"
    }`)

    // Convert Anchor IDL to Cogoma RootNode
    rootNode, err := nodesfromanchor.RootNodeFromAnchor(idl)
    if err != nil {
        panic(err)
    }

    // Access the converted nodes
    fmt.Printf("Root node standard: %s\n", rootNode.Standard())
    fmt.Printf("Root node version: %s\n", rootNode.Version())
    
    programNode := rootNode.Program()
    if programNode != nil {
        // Type assert to access program-specific methods
        if nameMethod, ok := programNode.(interface{ Name() string }); ok {
            fmt.Printf("Program name: %s\n", nameMethod.Name())
        }
    }
}
```

## Testing

All tests have been organized in the [`tests`](./tests/) directory. See the [tests README](./tests/README.md) for more information.

### Running Tests

To run all tests:

```bash
go test -v ./tests/
```

To run a specific test file:

```bash
go test -v ./tests/specific_test.go
```

### Test Data

Test data files are located in the [`test_data`](./test_data/) directory:
- `alias.json` - IDL with type aliases
- `ammv3.json` - AMM v3 program IDL
- `anchor_v00_test.json` - Sample Anchor v0.0 IDL
- `anchor_v01_test.json` - Sample Anchor v0.1 IDL
- `pump.json` - Pump.fun program IDL
- `scope.json` - Scope program IDL

## Package Structure

- `v00/` - Implementation for Anchor IDL v0.0
- `v01/` - Implementation for Anchor IDL v0.1
- `test_data/` - Test data files (JSON IDLs)
- `tests/` - All test cases
- `nodes_from_anchor.go` - Main entry point

## License

MIT