package node_types

import (
	"encoding/json"
	"fmt"
)

// HiddenPrefixTypeNode represents a type with hidden prefix data
type HiddenPrefixTypeNode struct {
	BaseTypeNode
	Type   TypeNode          `json:"type"`
	Prefix []ConstantValueNode `json:"prefix"`
}

// NewHiddenPrefixTypeNode creates a new HiddenPrefixTypeNode
func NewHiddenPrefixTypeNode(nodeType TypeNode, prefix ...ConstantValueNode) *HiddenPrefixTypeNode {
	// Calculate size based on the underlying type
	var totalSize *int
	isSized := false
	typeInfo := nodeType.GetTypeInfo()
	if typeInfo.IsSized && typeInfo.Size != nil {
		size := *typeInfo.Size
		// Add size of prefix values
		for _, prefixValue := range prefix {
			prefixInfo := prefixValue.GetValueType().GetTypeInfo()
			if prefixInfo.IsSized && prefixInfo.Size != nil {
				size += *prefixInfo.Size
			} else {
				isSized = false
				totalSize = nil
				break
			}
		}
		if isSized {
			totalSize = &size
		}
	}

	return &HiddenPrefixTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindHiddenPrefixType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Type:   nodeType,
		Prefix: prefix,
	}
}

// Clone creates a deep copy of the HiddenPrefixTypeNode
func (h *HiddenPrefixTypeNode) Clone() Node {
	clonedPrefix := make([]ConstantValueNode, len(h.Prefix))
	for i, prefix := range h.Prefix {
		clonedPrefix[i] = *prefix.Clone().(*ConstantValueNode)
	}
	return NewHiddenPrefixTypeNode(h.Type.Clone().(TypeNode), clonedPrefix...)
}

// Validate checks if the HiddenPrefixTypeNode is valid
func (h *HiddenPrefixTypeNode) Validate() error {
	if err := h.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if h.Type == nil {
		return fmt.Errorf("hiddenPrefix type cannot be nil")
	}

	if err := h.Type.Validate(); err != nil {
		return fmt.Errorf("invalid hiddenPrefix type: %w", err)
	}

	for i, prefix := range h.Prefix {
		if err := prefix.Validate(); err != nil {
			return fmt.Errorf("invalid hiddenPrefix prefix value at index %d: %w", i, err)
		}
	}

	return nil
}

// Children returns the child nodes
func (h *HiddenPrefixTypeNode) Children() []Node {
	children := make([]Node, 0, 1+len(h.Prefix))
	children = append(children, h.Type)
	for i := range h.Prefix {
		children = append(children, &h.Prefix[i])
	}
	return children
}

// AddPrefix adds a prefix value to the HiddenPrefixTypeNode
func (h *HiddenPrefixTypeNode) AddPrefix(prefix ConstantValueNode) *HiddenPrefixTypeNode {
	h.Prefix = append(h.Prefix, prefix)
	return h
}

// ToJSON serializes the HiddenPrefixTypeNode to JSON
func (h *HiddenPrefixTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(h.kind),
		"type":   h.Type,
		"prefix": h.Prefix,
	}
	return json.Marshal(data)
}
