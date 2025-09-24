package fragments

import (
	"fmt"
	"strings"

	"github.com/daog1/cogoma/renderers_py/utils"
)

// ProcessedField represents a field that has been processed with its manifests
type ProcessedField struct {
	FieldName  string // The name of the field
	PyType     string // Python type annotation
	BorshType  string // Borsh serialization type
	PyJSONType string // Python JSON type for TypedDict
}

// FieldContext represents the context for field processing
type FieldContext struct {
	Fields []ProcessedField
}

// GetFieldsJSON generates JSON field definitions for TypedDict
func GetFieldsJSON(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		parts = append(parts, fmt.Sprintf("    %s: %s", field.FieldName, field.PyJSONType))
	}

	return NewFragment(strings.Join(parts, "\n"))
}

// GetFieldsPy generates Python field definitions for dataclass
func GetFieldsPy(ctx FieldContext) PyFragment {
	renders := make([]string, 0, len(ctx.Fields))

	for _, field := range ctx.Fields {
		fieldType := field.PyType
		if fieldType == "" {
			fieldType = "typing.Any"
		}
		render := fmt.Sprintf("\n    %s: %s", field.FieldName, fieldType)
		renders = append(renders, render)
	}

	return PyFragment{Renders: renders, Imports: make(map[string][]string)}
}

// GetLayoutFields generates Borsh layout field definitions for CStruct
func GetLayoutFields(ctx FieldContext, prefix string) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for i, field := range ctx.Fields {
		fieldDef := fmt.Sprintf("\"%s\" / %s", field.FieldName, field.BorshType)
		if i < len(ctx.Fields)-1 {
			fieldDef += ","
		}
		parts = append(parts, fieldDef)
	}

	layout := strings.Join(parts, "\n        ")
	return NewFragment(layout)
}

// GetArgsToPy generates Python argument conversion
func GetArgsToPy(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		parts = append(parts, fmt.Sprintf("    %s: %s", field.FieldName, field.PyType))
	}

	return NewFragment(strings.Join(parts, "\n"))
}

// GetArgsToLayout generates layout argument conversion
func GetArgsToLayout(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for i, field := range ctx.Fields {
		fieldDef := fmt.Sprintf("        \"%s\" / %s", field.FieldName, field.BorshType)
		if i < len(ctx.Fields)-1 {
			fieldDef += ","
		}
		parts = append(parts, fieldDef)
	}

	return NewFragment(strings.Join(parts, "\n"))
}

// GetDiscriminatorConstantsFragment generates discriminator constants
// Note: This is currently handled separately in account_visitor.go due to complex discriminator logic
// TODO: Consider refactoring discriminator handling to use fragments for consistency
func GetDiscriminatorConstantsFragment(ctx FieldContext, discriminators interface{}, prefix string) Fragment {
	return NewFragment("")
}

// GetFieldsDecode generates field decoding logic
func GetFieldsDecode(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		parts = append(parts, fmt.Sprintf("        %s=dec.%s", field.FieldName, field.FieldName))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// GetFieldsFromDecode generates from decode logic
func GetFieldsFromDecode(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		parts = append(parts, fmt.Sprintf("        %s=dec[\"%s\"]", field.FieldName, field.FieldName))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// GetFieldsFromJSON generates from JSON logic
func GetFieldsFromJSON(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		// Check if it's a SolPubkey type for special handling
		var valueExpr string
		if field.PyType == "SolPubkey" {
			valueExpr = fmt.Sprintf("SolPubkey.from_string(obj[\"%s\"])", field.FieldName)
		} else {
			valueExpr = fmt.Sprintf("obj[\"%s\"]", field.FieldName)
		}
		parts = append(parts, fmt.Sprintf("        %s=%s", field.FieldName, valueExpr))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// GetFieldsToJSON generates to JSON logic
func GetFieldsToJSON(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		// Check if it's a SolPubkey type for special handling
		var valueExpr string
		if field.PyType == "SolPubkey" {
			valueExpr = fmt.Sprintf("str(self.%s)", field.FieldName)
		} else {
			valueExpr = fmt.Sprintf("self.%s", field.FieldName)
		}
		parts = append(parts, fmt.Sprintf("        \"%s\": %s", field.FieldName, valueExpr))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// GetFieldsToJSONEncodable generates to JSON encodable logic
func GetFieldsToJSONEncodable(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		parts = append(parts, fmt.Sprintf("        \"%s\": self.%s", field.FieldName, field.FieldName))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// GetArgsToJSONEncodable generates args to JSON encodable logic
func GetArgsToJSONEncodable(ctx FieldContext) Fragment {
	if len(ctx.Fields) == 0 {
		return NewFragment("")
	}

	var parts []string
	for _, field := range ctx.Fields {
		// Check if it's a list type for special handling
		var valueExpr string
		if strings.Contains(field.PyType, "list") || strings.Contains(field.PyType, "List") {
			valueExpr = fmt.Sprintf("list(map(lambda item:item.to_encodable(),args[\"%s\"]))", field.FieldName)
		} else {
			valueExpr = fmt.Sprintf("args[\"%s\"]", field.FieldName)
		}
		parts = append(parts, fmt.Sprintf("        \"%s\": %s", field.FieldName, valueExpr))
	}

	return NewFragment(strings.Join(parts, ",\n"))
}

// Helper functions for common patterns

// GenerateFieldAssignment generates a field assignment string
func GenerateFieldAssignment(fieldName, value string) string {
	return fmt.Sprintf("self.%s = %s", utils.SnakeCase(fieldName), value)
}

// GenerateDictItem generates a dictionary item
func GenerateDictItem(key, value string) string {
	return fmt.Sprintf("'%s': %s", key, value)
}

// GenerateListItem generates a list item
func GenerateListItem(items []string) string {
	return "[" + strings.Join(items, ", ") + "]"
}

// GenerateTupleItem generates a tuple item
func GenerateTupleItem(items []string) string {
	return "(" + strings.Join(items, ", ") + ")"
}
