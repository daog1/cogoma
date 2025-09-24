package v00

import (
	"fmt"

	node_types "github.com/daog1/cogoma/node_types"
)

// structTypeNodeFromAnchorV00 handles struct types from Anchor IDL v0.0
func structTypeNodeFromAnchorV00(fieldsData interface{}) (node_types.TypeNode, error) {
	var fields []*node_types.StructFieldTypeNode

	if fieldsSlice, ok := fieldsData.([]interface{}); ok {
		for _, fieldData := range fieldsSlice {
			if fieldMap, ok := fieldData.(map[string]interface{}); ok {
				field, err := structFieldTypeFromAnchorV00(fieldMap)
				if err != nil {
					return nil, fmt.Errorf("failed to parse struct field: %w", err)
				}
				fields = append(fields, field)
			}
		}
	}

	return node_types.NewStructTypeNode(fields...), nil
}

// structFieldTypeFromAnchorV00 handles individual struct fields from Anchor IDL v0.0
func structFieldTypeFromAnchorV00(fieldMap map[string]interface{}) (*node_types.StructFieldTypeNode, error) {
	// Get field name
	name, exists := fieldMap["name"].(string)
	if !exists {
		return nil, fmt.Errorf("struct field must have a name")
	}

	// Get field type
	typeData, exists := fieldMap["type"]
	if !exists {
		return nil, fmt.Errorf("struct field must have a type")
	}

	fieldType, err := TypeNodeFromAnchorV00(typeData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse struct field type: %w", err)
	}

	// Create the field
	field := node_types.NewStructFieldTypeNode(name, fieldType)

	// Add documentation if present
	if docsData, exists := fieldMap["docs"]; exists {
		if docsSlice, ok := docsData.([]interface{}); ok {
			docs := make([]string, 0, len(docsSlice))
			for _, doc := range docsSlice {
				if docStr, ok := doc.(string); ok {
					docs = append(docs, docStr)
				}
			}
			if len(docs) > 0 {
				field = field.WithDocs(node_types.ParseDocs(docs))
			}
		}
	}

	// Add default value if present
	if defaultValueData, exists := fieldMap["default"]; exists {
		// TODO: Handle default value parsing when needed
		// For now, we'll skip this as it requires more complex value node parsing
		_ = defaultValueData
	}

	return field, nil
}