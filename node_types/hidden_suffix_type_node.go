package node_types

import (
	"encoding/json"
	"fmt"
)

// HiddenSuffixTypeNode represents a type with hidden suffix data
type HiddenSuffixTypeNode struct {
	BaseTypeNode
	Type   TypeNode          `json:"type"`
	Suffix []ConstantValueNode `json:"suffix"`
}

// NewHiddenSuffixTypeNode creates a new HiddenSuffixTypeNode
func NewHiddenSuffixTypeNode(nodeType TypeNode, suffix ...ConstantValueNode) *HiddenSuffixTypeNode {
	// Calculate size based on the underlying type
	var totalSize *int
	isSized := false
	typeInfo := nodeType.GetTypeInfo()
	if typeInfo.IsSized && typeInfo.Size != nil {
		size := *typeInfo.Size
		// Add size of suffix values
		for _, suffixValue := range suffix {
			suffixInfo := suffixValue.GetValueType().GetTypeInfo()
			if suffixInfo.IsSized && suffixInfo.Size != nil {
				size += *suffixInfo.Size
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

	return &HiddenSuffixTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindHiddenSuffixType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    isSized,
				Size:       totalSize,
			},
		},
		Type:   nodeType,
		Suffix: suffix,
	}
}

// Clone creates a deep copy of the HiddenSuffixTypeNode
func (h *HiddenSuffixTypeNode) Clone() Node {
	clonedSuffix := make([]ConstantValueNode, len(h.Suffix))
	for i, suffix := range h.Suffix {
		clonedSuffix[i] = *suffix.Clone().(*ConstantValueNode)
	}
	return NewHiddenSuffixTypeNode(h.Type.Clone().(TypeNode), clonedSuffix...)
}

// Validate checks if the HiddenSuffixTypeNode is valid
func (h *HiddenSuffixTypeNode) Validate() error {
	if err := h.BaseTypeNode.Validate(); err != nil {
		return err
	}

	if h.Type == nil {
		return fmt.Errorf("hiddenSuffix type cannot be nil")
	}

	if err := h.Type.Validate(); err != nil {
		return fmt.Errorf("invalid hiddenSuffix type: %w", err)
	}

	for i, suffix := range h.Suffix {
		if err := suffix.Validate(); err != nil {
			return fmt.Errorf("invalid hiddenSuffix suffix value at index %d: %w", i, err)
		}
	}

	return nil
}

// Children returns the child nodes
func (h *HiddenSuffixTypeNode) Children() []Node {
	children := make([]Node, 0, 1+len(h.Suffix))
	children = append(children, h.Type)
	for i := range h.Suffix {
		children = append(children, &h.Suffix[i])
	}
	return children
}

// AddSuffix adds a suffix value to the HiddenSuffixTypeNode
func (h *HiddenSuffixTypeNode) AddSuffix(suffix ConstantValueNode) *HiddenSuffixTypeNode {
	h.Suffix = append(h.Suffix, suffix)
	return h
}

// ToJSON serializes the HiddenSuffixTypeNode to JSON
func (h *HiddenSuffixTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":   string(h.kind),
		"type":   h.Type,
		"suffix": h.Suffix,
	}
	return json.Marshal(data)
}
