package v01

import (
	"fmt"

	"github.com/daog1/cogoma/node_types"
)

// typeNodeFromAnchorV01 converts an Anchor IDL v0.1 type to a Cogoma TypeNode
func typeNodeFromAnchorV01(idlType interface{}) (node_types.TypeNode, error) {
	// Handle string types (leaf nodes)
	if typeStr, ok := idlType.(string); ok {
		switch typeStr {
		case "bool":
			return node_types.Boolean(), nil
		case "string":
			// String types in Anchor typically have a u32 prefix
			return node_types.NewSizePrefixTypeNode(
				node_types.Utf8String(),
				node_types.U32(),
			), nil
		case "pubkey":
			return node_types.PublicKey(), nil
		case "bytes":
			// Bytes types in Anchor typically have a u32 prefix
			return node_types.NewSizePrefixTypeNode(
				node_types.Bytes(),
				node_types.U32(),
			), nil
		case "u8", "u16", "u32", "u64", "u128", "i8", "i16", "i32", "i64", "i128", "f32", "f64", "shortU16":
			return node_types.NewNumberTypeNode(node_types.NumberFormat(typeStr), node_types.EndiannessLittleEndian), nil
		default:
			// Assume it's a defined type if not a built-in type
			return node_types.NewDefinedTypeLinkNode(node_types.ToCamelCase(typeStr)), nil
		}
	}

	// Handle object types
	if typeMap, ok := idlType.(map[string]interface{}); ok {
		// Array type
		if arrayData, exists := typeMap["array"]; exists {
			return arrayTypeNodeFromAnchorV01(arrayData)
		}

		// Vec type
		if vecType, exists := typeMap["vec"]; exists {
			return arrayTypeNodeFromAnchorV01Vec(vecType)
		}

		// Defined type link
		if definedData, exists := typeMap["defined"]; exists {
			// Handle both string and map formats
			if definedStr, ok := definedData.(string); ok {
				return node_types.NewDefinedTypeLinkNode(node_types.ToCamelCase(definedStr)), nil
			} else if definedMap, ok := definedData.(map[string]interface{}); ok {
				if name, exists := definedMap["name"].(string); exists {
					return node_types.NewDefinedTypeLinkNode(node_types.ToCamelCase(name)), nil
				}
			}
		}

		// Option type
		if _, exists := typeMap["option"]; exists {
			return optionTypeNodeFromAnchorV01(typeMap, false)
		}

		if _, exists := typeMap["coption"]; exists {
			return optionTypeNodeFromAnchorV01(typeMap, true)
		}

		// Struct and Tuple types
		if kind, exists := typeMap["kind"]; exists && kind == "struct" {
			if fieldsData, exists := typeMap["fields"]; exists {
				// Check if fields is an array of named fields (struct)
				if fieldsSlice, ok := fieldsData.([]interface{}); ok {
					// Check if it's a struct (fields have names) or tuple (fields don't have names)
					isStruct := false
					for _, field := range fieldsSlice {
						if fieldMap, ok := field.(map[string]interface{}); ok {
							if _, exists := fieldMap["name"]; exists {
								isStruct = true
								break
							}
						}
					}

					if isStruct {
						return structTypeNodeFromAnchorV01(fieldsSlice)
					} else {
						// It's actually a tuple type represented as struct with unnamed fields
						return tupleTypeNodeFromAnchorV01(fieldsSlice)
					}
				}
			}
			// Empty struct
			return node_types.NewStructTypeNode(), nil
		}

		// Enum type
		if kind, exists := typeMap["kind"]; exists && kind == "enum" {
			if variantsData, exists := typeMap["variants"]; exists {
				return enumTypeNodeFromAnchorV01(variantsData)
			}
		}

		// Alias type
		if kind, exists := typeMap["kind"]; exists && kind == "alias" {
			if valueData, exists := typeMap["value"]; exists {
				return typeNodeFromAnchorV01(valueData)
			}
		}

		// Type alias
		if kind, exists := typeMap["kind"]; exists && kind == "type" {
			if aliasData, exists := typeMap["alias"]; exists {
				return typeNodeFromAnchorV01(aliasData)
			}
		}
	}

	return nil, fmt.Errorf("unrecognized IDL type: %v", idlType)
}

// arrayTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 array to a Cogoma ArrayTypeNode
func arrayTypeNodeFromAnchorV01(arrayData interface{}) (node_types.TypeNode, error) {
	// Array format: [itemType, size]
	if arraySlice, ok := arrayData.([]interface{}); ok && len(arraySlice) == 2 {
		itemType, err := typeNodeFromAnchorV01(arraySlice[0])
		if err != nil {
			return nil, fmt.Errorf("failed to convert array item type: %w", err)
		}

		// For v0.1, arrays always have fixed size
		size := 0
		if sizeFloat, ok := arraySlice[1].(float64); ok {
			size = int(sizeFloat)
		}

		arrayNode := node_types.NewArrayTypeNode(
			itemType,
			node_types.NewFixedCountNode(size),
		)
		return arrayNode, nil
	}

	return nil, fmt.Errorf("invalid array format: %v", arrayData)
}

// arrayTypeNodeFromAnchorV01Vec converts an Anchor IDL v0.1 vec to a Cogoma ArrayTypeNode
func arrayTypeNodeFromAnchorV01Vec(vecType interface{}) (node_types.TypeNode, error) {
	itemType, err := typeNodeFromAnchorV01(vecType)
	if err != nil {
		return nil, fmt.Errorf("failed to convert vec item type: %w", err)
	}

	// Vec types in v0.1 always use u32 prefix
	arrayNode := node_types.NewArrayTypeNode(
		itemType,
		node_types.NewPrefixedCountNode(*node_types.U32()),
	)
	return arrayNode, nil
}

// optionTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 option to a Cogoma OptionTypeNode
func optionTypeNodeFromAnchorV01(typeMap map[string]interface{}, isCOption bool) (node_types.TypeNode, error) {
	// Get the item type
	var itemData interface{}
	if isCOption {
		itemData = typeMap["coption"]
	} else {
		itemData = typeMap["option"]
	}

	itemType, err := typeNodeFromAnchorV01(itemData)
	if err != nil {
		return nil, fmt.Errorf("failed to convert option item type: %w", err)
	}

	// Determine prefix type and fixed status
	var prefixType *node_types.NumberTypeNode
	fixed := false

	if isCOption {
		// COption uses u32 prefix and is fixed
		prefixType = node_types.U32()
		fixed = true
	} else {
		// Regular option uses u8 prefix and is not fixed
		prefixType = node_types.U8()
		fixed = false
	}

	// For non-fixed options, we wrap in SizePrefixTypeNode
	if !fixed {
		return node_types.NewSizePrefixTypeNode(
			node_types.NewOptionTypeNode(itemType),
			prefixType,
		), nil
	}

	// For fixed options, we return the OptionTypeNode directly
	return node_types.NewOptionTypeNode(itemType), nil
}

// structTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 struct to a Cogoma StructTypeNode
func structTypeNodeFromAnchorV01(fieldsSlice []interface{}) (node_types.TypeNode, error) {
	structType := node_types.NewStructTypeNode()

	// Convert fields
	for _, fieldData := range fieldsSlice {
		if fieldMap, ok := fieldData.(map[string]interface{}); ok {
			field, err := structFieldTypeNodeFromAnchorV01(fieldMap)
			if err != nil {
				return nil, fmt.Errorf("failed to convert struct field: %w", err)
			}
			structType.AddField(field)
		}
	}

	return structType, nil
}

// structFieldTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 struct field to a Cogoma StructFieldTypeNode
func structFieldTypeNodeFromAnchorV01(fieldMap map[string]interface{}) (*node_types.StructFieldTypeNode, error) {
	// Get name
	name, _ := fieldMap["name"].(string)
	nameCamelCase := node_types.ToCamelCase(name)

	// Get type
	typeData, exists := fieldMap["type"]
	if !exists {
		return nil, fmt.Errorf("struct field missing type")
	}

	fieldType, err := typeNodeFromAnchorV01(typeData)
	if err != nil {
		return nil, fmt.Errorf("failed to convert field type: %w", err)
	}

	// Parse docs
	var docs *node_types.Docs
	if docsData, exists := fieldMap["docs"]; exists {
		if docsSlice, ok := docsData.([]interface{}); ok && len(docsSlice) > 0 {
			// Join all doc strings
			var docStrings []string
			for _, doc := range docsSlice {
				if docStr, ok := doc.(string); ok {
					docStrings = append(docStrings, docStr)
				}
			}
			docs = &node_types.Docs{
				Description: fmt.Sprintf("%v", docStrings),
			}
		}
	}

	// Create struct field
	field := node_types.NewStructFieldTypeNode(nameCamelCase, fieldType)

	// Set docs if we have them
	if docs != nil {
		field.Docs = (*node_types.Docs)(docs)
	}

	return field, nil
}

// enumTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 enum to a Cogoma EnumTypeNode
func enumTypeNodeFromAnchorV01(variantsData interface{}) (node_types.TypeNode, error) {
	var variants []node_types.EnumVariantTypeNode

	// Convert variants
	if variantsSlice, ok := variantsData.([]interface{}); ok {
		for _, variantData := range variantsSlice {
			if variantMap, ok := variantData.(map[string]interface{}); ok {
				variant, err := enumVariantTypeNodeFromAnchorV01(variantMap)
				if err != nil {
					return nil, fmt.Errorf("failed to convert enum variant: %w", err)
				}
				variants = append(variants, variant)
			}
		}
	}

	enumType := node_types.NewEnumTypeNode(variants...)
	return enumType, nil
}

// enumVariantTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 enum variant to a Cogoma EnumVariantTypeNode
func enumVariantTypeNodeFromAnchorV01(variantMap map[string]interface{}) (node_types.EnumVariantTypeNode, error) {
	// Get name
	name, _ := variantMap["name"].(string)
	nameCamelCase := node_types.ToCamelCase(name)

	// Check if it's an empty variant (no fields)
	if _, exists := variantMap["fields"]; !exists {
		return node_types.NewEnumEmptyVariantTypeNode(nameCamelCase), nil
	}

	// Get fields
	fieldsData := variantMap["fields"]

	// Check if fields is an array of field definitions (struct variant)
	if fieldsSlice, ok := fieldsData.([]interface{}); ok {
		// Check if it's a struct variant (fields have names)
		isStruct := false
		for _, field := range fieldsSlice {
			if fieldMap, ok := field.(map[string]interface{}); ok {
				if _, exists := fieldMap["name"]; exists {
					isStruct = true
					break
				}
			}
		}

		if isStruct {
			// Struct variant
			structType := node_types.NewStructTypeNode()
			for _, field := range fieldsSlice {
				if fieldMap, ok := field.(map[string]interface{}); ok {
					fieldNode, err := structFieldTypeNodeFromAnchorV01(fieldMap)
					if err != nil {
						return nil, fmt.Errorf("failed to convert enum struct variant field: %w", err)
					}
					structType.AddField(fieldNode)
				}
			}
			return node_types.NewEnumStructVariantTypeNode(nameCamelCase, structType), nil
		} else {
			// Tuple variant
			types := make([]node_types.TypeNode, len(fieldsSlice))
			for i, field := range fieldsSlice {
				fieldType, err := typeNodeFromAnchorV01(field)
				if err != nil {
					return nil, fmt.Errorf("failed to convert enum tuple variant field: %w", err)
				}
				types[i] = fieldType
			}
			tupleType := node_types.NewTupleTypeNode(types...)
			return node_types.NewEnumTupleVariantTypeNode(nameCamelCase, tupleType), nil
		}
	}

	// If fields is not an array, it might be a single type (treated as tuple with one element)
	if fieldsData != nil {
		fieldType, err := typeNodeFromAnchorV01(fieldsData)
		if err != nil {
			return nil, fmt.Errorf("failed to convert enum tuple variant field: %w", err)
		}
		tupleType := node_types.NewTupleTypeNode(fieldType)
		return node_types.NewEnumTupleVariantTypeNode(nameCamelCase, tupleType), nil
	}

	// Default to empty variant
	return node_types.NewEnumEmptyVariantTypeNode(nameCamelCase), nil
}

// tupleTypeNodeFromAnchorV01 converts an Anchor IDL v0.1 tuple to a Cogoma TupleTypeNode
func tupleTypeNodeFromAnchorV01(fieldsSlice []interface{}) (node_types.TypeNode, error) {
	types := make([]node_types.TypeNode, len(fieldsSlice))
	for i, field := range fieldsSlice {
		fieldType, err := typeNodeFromAnchorV01(field)
		if err != nil {
			return nil, fmt.Errorf("failed to convert tuple item %d: %w", i, err)
		}
		types[i] = fieldType
	}
	return node_types.NewTupleTypeNode(types...), nil
}
