package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// enumTypeNodeFromAnchorV00 handles enum types from Anchor IDL v0.0
func enumTypeNodeFromAnchorV00(variantsData interface{}, typeMap map[string]interface{}) (node_types.TypeNode, error) {
	var variants []node_types.EnumVariantTypeNode

	if variantsSlice, ok := variantsData.([]interface{}); ok {
		for _, variantData := range variantsSlice {
			if variantMap, ok := variantData.(map[string]interface{}); ok {
				variant, err := enumVariantFromAnchorV00(variantMap)
				if err != nil {
					return nil, fmt.Errorf("failed to parse enum variant: %w", err)
				}
				variants = append(variants, variant)
			}
		}
	}

	enumNode := node_types.NewEnumTypeNode(variants...)

	// Check if size is specified
	if size, exists := typeMap["size"]; exists {
		if sizeStr, ok := size.(string); ok {
			numberType := node_types.NewNumberTypeNode(node_types.NumberFormat(sizeStr), node_types.EndiannessLittleEndian)
			enumNode = enumNode.WithSize(*numberType)
		}
	}

	return enumNode, nil
}

// enumVariantFromAnchorV00 handles individual enum variants from Anchor IDL v0.0
func enumVariantFromAnchorV00(variantMap map[string]interface{}) (node_types.EnumVariantTypeNode, error) {
	name, _ := variantMap["name"].(string)
	if name == "" {
		return nil, fmt.Errorf("enum variant must have a name")
	}

	// Check if fields exist
	if fieldsData, exists := variantMap["fields"]; exists {
		if fieldsSlice, ok := fieldsData.([]interface{}); ok && len(fieldsSlice) > 0 {
			// Check if it's a struct variant (named fields)
			if isStructVariant(fieldsSlice) {
				return enumStructVariantFromAnchorV00(name, fieldsSlice, variantMap)
			}
			// Otherwise treat as tuple variant
			return enumTupleVariantFromAnchorV00(name, fieldsSlice, variantMap)
		}
	}

	// Empty variant
	return enumEmptyVariantFromAnchorV00(name, variantMap)
}

// enumEmptyVariantFromAnchorV00 handles empty enum variants
func enumEmptyVariantFromAnchorV00(name string, variantMap map[string]interface{}) (node_types.EnumVariantTypeNode, error) {
	variant := node_types.NewEnumEmptyVariantTypeNode(name)

	// Check for discriminator
	if disc, exists := variantMap["discriminator"]; exists {
		if discFloat, ok := disc.(float64); ok {
			discriminator := int(discFloat)
			variant = node_types.NewEnumEmptyVariantTypeNodeWithDiscriminator(name, discriminator)
		}
	}

	return variant, nil
}

// enumStructVariantFromAnchorV00 handles struct enum variants
func enumStructVariantFromAnchorV00(name string, fieldsSlice []interface{}, variantMap map[string]interface{}) (node_types.EnumVariantTypeNode, error) {
	fields := make([]*node_types.StructFieldTypeNode, 0, len(fieldsSlice))

	for _, fieldData := range fieldsSlice {
		if fieldMap, ok := fieldData.(map[string]interface{}); ok {
			field, err := structFieldTypeFromAnchorV00(fieldMap)
			if err != nil {
				return nil, fmt.Errorf("failed to parse struct field in enum variant: %w", err)
			}
			fields = append(fields, field)
		}
	}

	structType := node_types.NewStructTypeNode(fields...)
	variant := node_types.NewEnumStructVariantTypeNode(name, structType)

	// Check for discriminator
	if disc, exists := variantMap["discriminator"]; exists {
		if discFloat, ok := disc.(float64); ok {
			discriminator := int(discFloat)
			variant = node_types.NewEnumStructVariantTypeNodeWithDiscriminator(name, structType, discriminator)
		}
	}

	return variant, nil
}

// enumTupleVariantFromAnchorV00 handles tuple enum variants
func enumTupleVariantFromAnchorV00(name string, fieldsSlice []interface{}, variantMap map[string]interface{}) (node_types.EnumVariantTypeNode, error) {
	items := make([]node_types.TypeNode, 0, len(fieldsSlice))

	for _, fieldData := range fieldsSlice {
		if fieldMap, ok := fieldData.(map[string]interface{}); ok {
			if fieldType, exists := fieldMap["type"]; exists {
				itemType, err := TypeNodeFromAnchorV00(fieldType)
				if err != nil {
					return nil, fmt.Errorf("failed to parse tuple item type in enum variant: %w", err)
				}
				items = append(items, itemType)
			}
		} else if fieldStr, ok := fieldData.(string); ok {
			// Direct type reference
			itemType, err := TypeNodeFromAnchorV00(fieldStr)
			if err != nil {
				return nil, fmt.Errorf("failed to parse tuple item type in enum variant: %w", err)
			}
			items = append(items, itemType)
		}
	}

	tupleType := node_types.NewTupleTypeNode(items...)
	variant := node_types.NewEnumTupleVariantTypeNode(name, tupleType)

	// Check for discriminator
	if disc, exists := variantMap["discriminator"]; exists {
		if discFloat, ok := disc.(float64); ok {
			discriminator := int(discFloat)
			variant = node_types.NewEnumTupleVariantTypeNodeWithDiscriminator(name, tupleType, discriminator)
		}
	}

	return variant, nil
}

// isStructVariant checks if a variant is a struct variant (has named fields)
func isStructVariant(fieldsSlice []interface{}) bool {
	if len(fieldsSlice) == 0 {
		return false
	}

	// Check if the first field has "name" and "type" properties
	if fieldMap, ok := fieldsSlice[0].(map[string]interface{}); ok {
		_, hasName := fieldMap["name"]
		_, hasType := fieldMap["type"]
		return hasName && hasType
	}

	return false
}