package node_types

import (
	"encoding/json"
	"fmt"
)

// ResolverValueNode represents a resolver value with dependencies
type ResolverValueNode struct {
	BaseJSONNode
	Name      string                `json:"name"`
	Docs      *Docs                 `json:"docs,omitempty"`
	DependsOn []ContextualValueNode `json:"dependsOn,omitempty"`
}

// NewResolverValueNode creates a new ResolverValueNode
func NewResolverValueNode(name string) *ResolverValueNode {
	return &ResolverValueNode{
		BaseJSONNode: BaseJSONNode{
			BaseNode: BaseNode{kind: NodeKindResolverValue},
		},
		Name: name,
	}
}

// Clone creates a deep copy of the ResolverValueNode
func (r *ResolverValueNode) Clone() Node {
	clone := NewResolverValueNode(r.Name)

	if r.Docs != nil {
		docs := *r.Docs
		clone.Docs = &docs
	}

	// Clone dependsOn slice
	if r.DependsOn != nil {
		clone.DependsOn = make([]ContextualValueNode, len(r.DependsOn))
		for i, dep := range r.DependsOn {
			if dep != nil {
				clone.DependsOn[i] = dep.Clone().(ContextualValueNode)
			}
		}
	}

	return clone
}

// Validate checks if the ResolverValueNode is valid
func (r *ResolverValueNode) Validate() error {
	if err := r.BaseJSONNode.Validate(); err != nil {
		return err
	}

	if r.Name == "" {
		return fmt.Errorf("resolver value name cannot be empty")
	}

	// Validate dependencies
	for i, dep := range r.DependsOn {
		if dep == nil {
			return fmt.Errorf("dependency at index %d cannot be nil", i)
		}
		if err := dep.Validate(); err != nil {
			return fmt.Errorf("invalid dependency at index %d: %w", i, err)
		}
	}

	return nil
}

// Children returns the child nodes
func (r *ResolverValueNode) Children() []Node {
	children := make([]Node, 0, len(r.DependsOn))
	for _, dep := range r.DependsOn {
		if dep != nil {
			children = append(children, dep)
		}
	}
	return children
}

// GetName returns the name of the resolver value
func (r *ResolverValueNode) GetName() string {
	return r.Name
}

// GetDocs returns the documentation
func (r *ResolverValueNode) GetDocs() *Docs {
	return r.Docs
}

// GetDependsOn returns the dependencies
func (r *ResolverValueNode) GetDependsOn() []ContextualValueNode {
	return r.DependsOn
}

// WithDocs sets the documentation for the ResolverValueNode
func (r *ResolverValueNode) WithDocs(docs Docs) *ResolverValueNode {
	r.Docs = &docs
	return r
}

// AddDependsOn adds a dependency to the ResolverValueNode
func (r *ResolverValueNode) AddDependsOn(dep ContextualValueNode) *ResolverValueNode {
	r.DependsOn = append(r.DependsOn, dep)
	return r
}

// ToJSON serializes the ResolverValueNode to JSON
func (r *ResolverValueNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":      string(r.kind),
		"name":      r.Name,
		"docs":      r.Docs,
		"dependsOn": r.DependsOn,
	}
	return json.Marshal(data)
}
