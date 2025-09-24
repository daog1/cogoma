# Visitors Package

The visitors package provides functionality for visiting and manipulating node trees in the Cogoma IDL parser. It is a Go implementation of the Codama visitors-core package.

## Features

- **NodePath**: Functions for working with node paths
- **NodeStack**: Stack implementation for managing node traversal
- **LinkableDictionary**: Dictionary for storing and retrieving linkable nodes
- **Visitor Pattern**: Core visitor pattern implementation for node traversal
- **Pipe**: Function composition utilities
- **RecordLinkables**: Utilities for recording linkable nodes during traversal

## Installation

```bash
go get github.com/daog1/cogoma/visitors
```

## Usage

### NodePath

```go
import "github.com/daog1/cogoma/visitors"

// Create a path of nodes
path := visitors.NodePath{programNode, accountNode}

// Get the last node from the path
lastNode := visitors.GetLastNodeFromPath(path)

// Find a specific node in the path
accountNode := visitors.FindFirstNodeFromPath(path, []types.NodeKind{types.AccountNodeKind})
```

### NodeStack

```go
import "github.com/daog1/cogoma/visitors"

// Create a new node stack
stack := visitors.NewNodeStack()

// Push nodes onto the stack
stack.Push(programNode)
stack.Push(accountNode)

// Pop nodes from the stack
node := stack.Pop()

// Get the current path
path := stack.GetPath()
```

### LinkableDictionary

```go
import "github.com/daog1/cogoma/visitors"

// Create a new linkable dictionary
ld := visitors.NewLinkableDictionary()

// Record a path
ld.RecordPath(path)

// Check if a link exists
exists := ld.Has(linkPath)

// Get a linkable node
node := ld.Get(linkPath)
```

### Visitor Pattern

```go
import "github.com/daog1/cogoma/visitors"

// Create a visitor
visitor := visitors.NewBaseVisitor(func(node types.Node) string {
    return string(node.Kind())
})

// Visit a node
result := visitor.Visit(someNode)

// Create an identity visitor
identityVisitor := visitors.IdentityVisitor([]types.NodeKind{types.ProgramNodeKind, types.AccountNodeKind})
```

### Pipe

```go
import "github.com/daog1/cogoma/visitors"

// Compose functions using pipe
result := visitors.Pipe3(
    initialValue,
    func(x int) int { return x * 2 },
    func(x int) int { return x + 1 },
    func(x int) int { return x * 3 }
)
```

## Testing

To run tests:

```bash
go test ./visitors/...
```

## License

MIT