package node_types

// NestedTypeNode represents a type that can be nested within other type nodes
// This is a marker interface for types that can be wrapped by modifier types
type NestedTypeNode interface {
	TypeNode
}
