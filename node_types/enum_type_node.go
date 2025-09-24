package node_types

import (
	"encoding/json"
	"fmt"
)

// EnumTypeNode represents an enum type with variants
type EnumTypeNode struct {
	BaseTypeNode
	Variants []EnumVariantTypeNode `json:"variants"`
	Size     NumberTypeNode        `json:"size"`
}

// NewEnumTypeNode creates a new enum type node with default u8 size
func NewEnumTypeNode(variants ...EnumVariantTypeNode) *EnumTypeNode {
	// Default size is u8 number type node
	defaultSize := NewNumberTypeNode(NumberFormatU8, EndiannessLittleEndian)

	// Size of the discriminator (default u8)
	size := 1

	return &EnumTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindEnumType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &size,
			},
		},
		Variants: variants,
		Size:     *defaultSize,
	}
}

// NewEnumTypeNodeWithSize creates a new enum type node with a specific size
func NewEnumTypeNodeWithSize(variants []EnumVariantTypeNode, size NumberTypeNode) *EnumTypeNode {
	// Size of the discriminator
	typeSize := 1

	return &EnumTypeNode{
		BaseTypeNode: BaseTypeNode{
			BaseJSONNode: BaseJSONNode{
				BaseNode: BaseNode{kind: NodeKindEnumType},
			},
			typeInfo: TypeInfo{
				IsNullable: false,
				IsSized:    true,
				Size:       &typeSize,
			},
		},
		Variants: variants,
		Size:     size,
	}
}

// Clone creates a deep copy of the enum type node
func (e *EnumTypeNode) Clone() Node {
	clonedVariants := make([]EnumVariantTypeNode, len(e.Variants))
	for i, variant := range e.Variants {
		clonedVariants[i] = variant.Clone().(EnumVariantTypeNode)
	}
	
	cloned := NewEnumTypeNodeWithSize(clonedVariants, *e.Size.Clone().(*NumberTypeNode))
	cloned.typeInfo = e.typeInfo
	return cloned
}

// Validate checks if the enum type node is valid
func (e *EnumTypeNode) Validate() error {
	if err := e.BaseTypeNode.Validate(); err != nil {
		return err
	}

	// Validate variants
	if len(e.Variants) == 0 {
		return fmt.Errorf("enum type must have at least one variant")
	}

	// Check for duplicate variant names
	variantNames := make(map[string]bool)
	for _, variant := range e.Variants {
		name := variant.GetName()
		if variantNames[name] {
			return fmt.Errorf("duplicate variant name: %s", name)
		}
		variantNames[name] = true

		if err := variant.Validate(); err != nil {
			return fmt.Errorf("invalid variant %s: %w", name, err)
		}
	}

	// Validate size
	if err := e.Size.Validate(); err != nil {
		return fmt.Errorf("invalid enum size: %w", err)
	}

	return nil
}

// Children returns the child nodes of the enum type node
func (e *EnumTypeNode) Children() []Node {
	children := make([]Node, 0, len(e.Variants)+1)
	for _, variant := range e.Variants {
		children = append(children, variant)
	}
	children = append(children, &e.Size)
	return children
}

// GetVariants returns the variants of the enum type node
func (e *EnumTypeNode) GetVariants() []EnumVariantTypeNode {
	return e.Variants
}

// GetSize returns the size of the enum type node
func (e *EnumTypeNode) GetSize() NumberTypeNode {
	return e.Size
}

// WithSize returns a new enum type node with the specified size
func (e *EnumTypeNode) WithSize(size NumberTypeNode) *EnumTypeNode {
	return NewEnumTypeNodeWithSize(e.Variants, size)
}

// IsScalarEnum checks if the enum is a scalar enum (all variants are empty)
func (e *EnumTypeNode) IsScalarEnum() bool {
	for _, variant := range e.Variants {
		if variant.Kind() != NodeKindEnumEmptyVariantType {
			return false
		}
	}
	return true
}

// IsDataEnum checks if the enum is a data enum (has at least one non-empty variant)
func (e *EnumTypeNode) IsDataEnum() bool {
	return !e.IsScalarEnum()
}

// ToJSON serializes the enum type node to JSON
func (e *EnumTypeNode) ToJSON() ([]byte, error) {
	data := map[string]interface{}{
		"kind":     string(e.kind),
		"variants": e.Variants,
		"size":     e.Size,
	}
	return json.Marshal(data)
}