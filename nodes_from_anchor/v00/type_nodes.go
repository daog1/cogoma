package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// TypeNodeFromAnchorV00 converts an Anchor IDL v0.0 type to a Cogoma TypeNode
func TypeNodeFromAnchorV00(idlType interface{}) (node_types.TypeNode, error) {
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
		case "publicKey":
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
			return arrayTypeNodeFromAnchorV00(arrayData)
		}

		// Vec type
		if vecType, exists := typeMap["vec"]; exists {
			return arrayTypeNodeFromAnchorV00Vec(vecType, typeMap)
		}

		// Defined link
		if defined, exists := typeMap["defined"]; exists {
			if definedStr, ok := defined.(string); ok {
				return node_types.NewDefinedTypeLinkNode(node_types.ToCamelCase(definedStr)), nil
			}
		}

		// Enum type
		if kind, exists := typeMap["kind"]; exists {
			if kindStr, ok := kind.(string); ok && kindStr == "enum" {
				if variants, exists := typeMap["variants"]; exists {
					return enumTypeNodeFromAnchorV00(variants, typeMap)
				}
			}
		}

		// Alias type
		if kind, exists := typeMap["kind"]; exists {
			if kindStr, ok := kind.(string); ok && kindStr == "alias" {
				if value, exists := typeMap["value"]; exists {
					return TypeNodeFromAnchorV00(value)
				}
			}
		}

		// Map type
		if hashMap, exists := typeMap["hashMap"]; exists {
			return mapTypeNodeFromAnchorV00(hashMap, typeMap)
		}
		if bTreeMap, exists := typeMap["bTreeMap"]; exists {
			return mapTypeNodeFromAnchorV00(bTreeMap, typeMap)
		}

		// Option type
		if option, exists := typeMap["option"]; exists {
			return optionTypeNodeFromAnchorV00(option, typeMap)
		}
		if coption, exists := typeMap["coption"]; exists {
			return optionTypeNodeFromAnchorV00(coption, typeMap)
		}

		// Set type
		if hashSet, exists := typeMap["hashSet"]; exists {
			return setTypeNodeFromAnchorV00(hashSet, typeMap)
		}
		if bTreeSet, exists := typeMap["bTreeSet"]; exists {
			return setTypeNodeFromAnchorV00(bTreeSet, typeMap)
		}

		// Struct type
		if kind, exists := typeMap["kind"]; exists {
			if kindStr, ok := kind.(string); ok && kindStr == "struct" {
				if fields, exists := typeMap["fields"]; exists {
					return structTypeNodeFromAnchorV00(fields)
				}
			}
		}

		// Tuple type
		if tuple, exists := typeMap["tuple"]; exists {
			if tupleSlice, ok := tuple.([]interface{}); ok {
				return tupleTypeNodeFromAnchorV00(tupleSlice)
			}
		}
	}

	return nil, fmt.Errorf("unrecognized IDL type: %v", idlType)
}

// Helper function to check if an interface is a slice with a specific length
func isArrayOfSize(array interface{}, size int) bool {
	if slice, ok := array.([]interface{}); ok {
		return len(slice) == size
	}
	return false
}
