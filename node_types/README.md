# node_types Package

This package provides a modern implementation of the Codama IDL node system for Go. This package offers improved type safety, better performance, and a more idiomatic Go API compared to the legacy implementation.

## Features


### 1. Builder Pattern & Convenience Functions

Fluent builder APIs combined with convenience functions make it easy to construct complex node hierarchies:

```go
// Build a token account structure similar to SPL Token using convenience functions
tokenAccount := nodes.Struct(
    nodes.PublicKeyField("mint"),
    nodes.PublicKeyField("owner"),
    nodes.U64Field("amount"),
    nodes.FieldWithDefault(
        "delegateOption",
        nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ),
    nodes.U8Field("state"),
    nodes.FieldWithDefault(
        "isNative",
        nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ),
)

// Or using the builder pattern
tokenAccount := nodes.NewStructTypeNodeBuilder().
    AddField("mint", nodes.PublicKey()).
    AddField("owner", nodes.PublicKey()).
    AddField("amount", nodes.U64()).
    AddFieldWithDefault(
        "delegateOption",
        nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8()),
        nodes.NewNoneValueNode(nodes.NewOptionTypeNodeWithPrefix(nodes.PublicKey(), *nodes.U8())),
        nodes.DefaultValueStrategyOptional,
    ).
    AddField("state", nodes.U8()).
    AddFieldWithDocs(
        "isNative",
        nodes.NewOptionTypeNodeWithPrefix(nodes.U64(), *nodes.U8()),
        nodes.Docs{Description: "If this account is associated with the native mint, this field will be set to the equivalent amount of SOL"},
    ).
    Build()
```

### 2. JSON Serialization/Deserialization

All nodes support JSON serialization and deserialization:

```go
// Serialize to JSON
jsonBytes, err := node.ToJSON()
if err != nil {
    // handle error
}

// Deserialize from JSON
err = node.FromJSON(jsonBytes)
if err != nil {
    // handle error
}
```

### 3. Visitor Pattern

The package includes a full visitor pattern implementation for traversing node trees:

```go
// NodeCounter is a visitor that counts different node types
type NodeCounter struct {
    counts map[nodes.NodeKind]int
}

func (nc *NodeCounter) Visit(node nodes.Node) error {
    if nc.counts == nil {
        nc.counts = make(map[nodes.NodeKind]int)
    }
    nc.counts[node.Kind()]++
    return nil
}

func (nc *NodeCounter) VisitChildren() bool {
    return true
}

// Walk the structure and count nodes
counter := &NodeCounter{}
walker := nodes.NewWalker[nodes.Node](counter)
err := walker.Walk(structType)
```

### 4. Pipeline Transformations

Support for functional transformations using pipelines:

```go
// Create a transformation that changes endianness
endianTransform := func(node nodes.Node) (nodes.Node, error) {
    if numberNode, ok := node.(*nodes.NumberTypeNode); ok {
        if numberNode.Endian == nodes.EndiannessLittleEndian {
            return nodes.NewNumberTypeNode(numberNode.Format, nodes.EndiannessBigEndian), nil
        }
    }
    return node, nil
}

// Create pipeline
pipeline := nodes.NewPipeline[nodes.Node]().AddStep(endianTransform)

// Apply transformation
transformed, err := pipeline.Execute(original)
```

## Node Types

The package implements all Codama IDL node types:

- **Type Nodes**: Number, String, Boolean, Bytes, PublicKey, Struct, Array, Option, Enum, Map, Set, Tuple, etc.
- **Value Nodes**: Number, String, Boolean, Bytes, PublicKey, Struct, Array, Some, None, Constant, Enum, Map, Set, Tuple, etc.
- **Program Nodes**: Root, Program, Account, Instruction, DefinedType, Error, Pda, etc.
- **Support Nodes**: Discriminator, Count, Link, etc.

### Advanced Features

- **Type Name Resolution**: Convert string type names to node types using `GetTypeByName()`
- **Node Registry**: Factory pattern for dynamic node creation
- **Transformation Pipelines**: Functional transformations on node trees
- **Comprehensive Validation**: Type checking and constraint validation

## Convenience Functions

The package provides extensive convenience functions to simplify common operations:

### Numeric Types

```go
// All numeric formats with little-endian byte order
u8 := nodes.U8()      // uint8
u16 := nodes.U16()    // uint16
u32 := nodes.U32()    // uint32
u64 := nodes.U64()    // uint64
u128 := nodes.U128()  // uint128

i8 := nodes.I8()      // int8
i16 := nodes.I16()    // int16
i32 := nodes.I32()    // int32
i64 := nodes.I64()    // int64
i128 := nodes.I128()  // int128

f32 := nodes.F32()    // float32
f64 := nodes.F64()    // float64
```

### Other Types

```go
// String and encoding types
utf8String := nodes.Utf8String()
base58String := nodes.Base58String()

// Other primitive types
boolean := nodes.Boolean()
bytes := nodes.Bytes()
pubkey := nodes.PublicKey()
```

### Value Constructors

```go
// Numeric values
zero := nodes.U8Val(0)
maxU32 := nodes.U32Val(4294967295)
pi := nodes.F64Val(3.14159)

// Other values
name := nodes.StringVal("Alice")
isActive := nodes.BooleanValue(true, nodes.Boolean())
key := nodes.PublicKeyValue("11111111111111111111111111111112", nodes.PublicKey())
```

### Field Constructors

```go
// Basic fields
id := nodes.U64Field("id")
name := nodes.StringField("name")
owner := nodes.PublicKeyField("owner")
active := nodes.BooleanField("active")

// Fields with defaults
balance := nodes.FieldWithDefault("balance", nodes.U64(), nodes.U64Val(0))
```

### Composite Types

```go
// Struct
user := nodes.Struct(
    nodes.U64Field("id"),
    nodes.StringField("name"),
    nodes.PublicKeyField("owner"),
)

// Tuple
point := nodes.Tuple(nodes.U32(), nodes.U32())

// Map and Set
scores := nodes.Map(nodes.StringField("name"), nodes.U32())
tags := nodes.Set(nodes.Utf8String())
```

### Enum Constructors

```go
// Empty variant
none := nodes.EnumEmpty("None")

// Struct variant
userVariant := nodes.EnumStruct("User",
    nodes.U64Field("id"),
    nodes.StringField("name"),
)

// Tuple variant
pointVariant := nodes.EnumTuple("Point", nodes.U32(), nodes.U32())

// Complete enum
status := nodes.Enum(none, userVariant, pointVariant)
```

### Constants and Discriminators

```go
// Constants
magic := nodes.ConstBytes([]byte{1, 2, 3, 4})
version := nodes.ConstU8(1)

// Discriminators
fieldDisc := nodes.FieldDisc("type", []byte{0})
```

## Installation

```bash
go get github.com/daog1/cogoma/node_types
```

## Usage

```go
import "github.com/daog1/cogoma/node_types"

// Create a simple struct type using convenience functions
structType := nodes.Struct(
    nodes.U64Field("id"),
    nodes.StringField("name"),
)

// Or using the builder pattern
structType := nodes.NewStructTypeNodeBuilder().
    AddField("id", nodes.U64()).
    AddField("name", nodes.Utf8String()).
    Build()

// Validate the node
err := structType.Validate()
if err != nil {
    // handle validation error
}

// Serialize to JSON
jsonData, err := structType.ToJSON()
if err != nil {
    // handle serialization error
}
```

### Convenience Functions

The package provides extensive convenience functions for common operations:

```go
// Type constructors
u64Type := nodes.U64()
stringType := nodes.Utf8String()
pubkeyType := nodes.PublicKey()

// Value constructors
idValue := nodes.U64Val(123)
nameValue := nodes.StringVal("example")
pubkeyValue := nodes.PublicKeyValue("11111111111111111111111111111112", pubkeyType)

// Field constructors
idField := nodes.U64Field("id")
nameField := nodes.StringField("name")
ownerField := nodes.PublicKeyField("owner")

// Struct constructor
userStruct := nodes.Struct(idField, nameField, ownerField)
```

## Testing

The package includes comprehensive test coverage with examples demonstrating all major features.

To run tests:

```bash
go test ./...
```

To run tests with coverage:

```bash
go test -cover ./...
```

To run specific test examples:

```bash
go test -run TestBasicTypeNodes
```

## Examples

See `example_test.go` for comprehensive examples demonstrating:

- Basic type and value node creation
- Complex struct building
- Builder pattern usage
- Visitor pattern implementation
- JSON serialization/deserialization
- Validation scenarios
- Transformation pipelines

## Contributing

Contributions are welcome! Please ensure:

1. All tests pass: `go test ./...`
2. Code follows Go conventions
3. New features include comprehensive tests
4. Documentation is updated for API changes

## Requirements

- Go 1.24.7 or later
- Dependencies are managed via `go.mod`

## License

MIT