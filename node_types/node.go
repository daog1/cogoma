package node_types

import (
	"encoding/json"
	"fmt"

	"github.com/bytedance/sonic/ast"
)

// NodeKind represents the type of a node
type NodeKind string

// Node is the base interface for all node types
type Node interface {
	Kind() NodeKind
	Validate() error
	Clone() Node
}

// BaseNode provides common functionality for all nodes
type BaseNode struct {
	kind NodeKind
}

func (b *BaseNode) Kind() NodeKind {
	return b.kind
}

func (b *BaseNode) Validate() error {
	if b.kind == "" {
		return fmt.Errorf("node kind cannot be empty")
	}
	return nil
}

// NodeWithChildren represents nodes that can contain child nodes
type NodeWithChildren[T Node] interface {
	Node
	Children() []T
	AddChild(child T) error
	RemoveChild(index int) error
}

// NodeWithData represents nodes that contain data
type NodeWithData[T any] interface {
	Node
	Data() T
	SetData(data T)
}

// Visitor interface for traversing nodes
type Visitor[T Node] interface {
	Visit(node T) error
	VisitChildren() bool
}

// Walker provides functionality to traverse node trees
type Walker[T Node] struct {
	visitor Visitor[T]
}

func NewWalker[T Node](visitor Visitor[T]) *Walker[T] {
	return &Walker[T]{visitor: visitor}
}

func (w *Walker[T]) Walk(node T) error {
	if err := w.visitor.Visit(node); err != nil {
		return err
	}

	if !w.visitor.VisitChildren() {
		return nil
	}

	// Handle nodes with children - use interface{} conversion for generic compatibility
	if nodeInterface, ok := any(node).(interface{ Children() []Node }); ok {
		for _, child := range nodeInterface.Children() {
			if typedChild, ok := child.(T); ok {
				if err := w.Walk(typedChild); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// JSONSerializable provides JSON serialization for nodes
type JSONSerializable interface {
	ToJSON() ([]byte, error)
	FromJSON(data []byte) error
	FromJSONNode(jsonRoot *ast.Node) error
}

// MarshalableNode combines Node and JSONSerializable interfaces
type MarshalableNode interface {
	Node
	JSONSerializable
}

// BaseJSONNode provides JSON serialization for nodes
type BaseJSONNode struct {
	BaseNode
}

func (b *BaseJSONNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind": string(b.kind),
	}
	return json.Marshal(data)
}

func (b *BaseJSONNode) FromJSON(data []byte) error {
	var nodeData map[string]interface{}
	if err := json.Unmarshal(data, &nodeData); err != nil {
		return err
	}

	if kind, ok := nodeData["kind"].(string); ok {
		b.kind = NodeKind(kind)
	}

	return nil
}

func (b *BaseJSONNode) FromJSONNode(jsonRoot *ast.Node) error {
	if kindNode := jsonRoot.Get("kind"); kindNode.Valid() {
		if kind, err := kindNode.String(); err == nil {
			b.kind = NodeKind(kind)
		}
	}
	
	return nil
}

// NodeBuilder interface for building nodes with fluent API
type NodeBuilder[T Node] interface {
	Build() (T, error)
	Validate() error
}

// NodeFactory creates nodes of specific types
type NodeFactory[T Node] interface {
	Create() T
	CreateFromData(data interface{}) (T, error)
}

// NodeRegistry maintains a registry of node types and factories
type NodeRegistry struct {
	factories map[NodeKind]interface{}
}

func NewNodeRegistry() *NodeRegistry {
	return &NodeRegistry{
		factories: make(map[NodeKind]interface{}),
	}
}

func (nr *NodeRegistry) Register(kind NodeKind, factory interface{}) {
	nr.factories[kind] = factory
}

func (nr *NodeRegistry) Create(kind NodeKind) (Node, error) {
	factory, exists := nr.factories[kind]
	if !exists {
		return nil, fmt.Errorf("no factory registered for node kind: %s", kind)
	}

	nodeFactory, ok := factory.(interface{ Create() Node })
	if !ok {
		return nil, fmt.Errorf("factory type mismatch for node kind: %s", kind)
	}

	return nodeFactory.Create(), nil
}

// Transform function type for node transformations
type Transform[T Node, U Node] func(T) (U, error)

// Transformer applies transformations to nodes
type Transformer[T Node, U Node] struct {
	transform Transform[T, U]
}

func NewTransformer[T Node, U Node](transform Transform[T, U]) *Transformer[T, U] {
	return &Transformer[T, U]{transform: transform}
}

func (t *Transformer[T, U]) Transform(node T) (U, error) {
	return t.transform(node)
}

// Pipeline for chaining transformations
type Pipeline[T Node] struct {
	steps []func(T) (T, error)
}

func NewPipeline[T Node]() *Pipeline[T] {
	return &Pipeline[T]{steps: make([]func(T) (T, error), 0)}
}

func (p *Pipeline[T]) AddStep(step func(T) (T, error)) *Pipeline[T] {
	p.steps = append(p.steps, step)
	return p
}

func (p *Pipeline[T]) Execute(node T) (T, error) {
	current := node
	for _, step := range p.steps {
		var err error
		current, err = step(current)
		if err != nil {
			return current, err
		}
	}
	return current, nil
}
