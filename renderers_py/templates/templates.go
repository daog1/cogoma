package templates

import (
	"embed"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/CloudyKit/jet/v6"
	node_types "github.com/daog1/cogoma/node_types"
)

//go:embed pages/*.jet
var templateFS embed.FS

// TemplateManager manages templates
type TemplateManager struct {
	set *jet.Set
}

// NewTemplateManager creates a new template manager
func NewTemplateManager() *TemplateManager {
	loader := jet.NewInMemLoader()

	// Load embedded templates
	entries, err := templateFS.ReadDir("pages")
	if err == nil {
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".jet") {
				content, err := templateFS.ReadFile(filepath.Join("pages", entry.Name()))
				if err == nil {
					name := strings.TrimSuffix(entry.Name(), ".jet")
					loader.Set(name, string(content))
				}
			}
		}
	}

	set := jet.NewSet(loader)

	// Add global functions
	set.AddGlobalFunc("camelCase", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf("")
		}
		if str, ok := a.Get(0).Interface().(string); ok {
			return reflect.ValueOf(string(node_types.ToCamelCase(str)))
		}
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("pascalCase", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf("")
		}
		if str, ok := a.Get(0).Interface().(string); ok {
			return reflect.ValueOf(string(node_types.ToPascalCase(str)))
		}
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("notKeywordCase", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf("")
		}
		if str, ok := a.Get(0).Interface().(string); ok {
			pascal := string(node_types.ToPascalCase(str))
			// Handle Python keywords
			switch pascal {
			case "None":
				return reflect.ValueOf("None_")
			case "True":
				return reflect.ValueOf("True_")
			case "False":
				return reflect.ValueOf("False_")
			default:
				return reflect.ValueOf(pascal)
			}
		}
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("lower", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf("")
		}
		if str, ok := a.Get(0).Interface().(string); ok {
			return reflect.ValueOf(strings.ToLower(str))
		}
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("title", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf("")
		}
		if str, ok := a.Get(0).Interface().(string); ok {
			return reflect.ValueOf(strings.Title(str))
		}
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("add", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() < 2 {
			return reflect.ValueOf(0)
		}
		if a1, ok := a.Get(0).Interface().(int); ok {
			if a2, ok := a.Get(1).Interface().(int); ok {
				return reflect.ValueOf(a1 + a2)
			}
		}
		return reflect.ValueOf(0)
	})

	set.AddGlobalFunc("and", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() < 2 {
			return reflect.ValueOf(false)
		}
		if b1, ok := a.Get(0).Interface().(bool); ok {
			if b2, ok := a.Get(1).Interface().(bool); ok {
				return reflect.ValueOf(b1 && b2)
			}
		}
		return reflect.ValueOf(false)
	})

	set.AddGlobalFunc("or", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() < 2 {
			return reflect.ValueOf(false)
		}
		if b1, ok := a.Get(0).Interface().(bool); ok {
			if b2, ok := a.Get(1).Interface().(bool); ok {
				return reflect.ValueOf(b1 || b2)
			}
		}
		return reflect.ValueOf(false)
	})

	set.AddGlobalFunc("not", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf(true)
		}
		if b, ok := a.Get(0).Interface().(bool); ok {
			return reflect.ValueOf(!b)
		}
		return reflect.ValueOf(true)
	})

	set.AddGlobalFunc("len", func(a jet.Arguments) reflect.Value {
		if a.NumOfArguments() == 0 {
			return reflect.ValueOf(0)
		}
		arg := a.Get(0).Interface()
		if s, ok := arg.([]interface{}); ok {
			return reflect.ValueOf(len(s))
		}
		if s, ok := arg.([]map[string]interface{}); ok {
			return reflect.ValueOf(len(s))
		}
		return reflect.ValueOf(0)
	})

	set.AddGlobalFunc("error", func(a jet.Arguments) reflect.Value {
		return reflect.ValueOf("")
	})

	set.AddGlobalFunc("macro", func(a jet.Arguments) reflect.Value {
		return reflect.ValueOf("")
	})

	return &TemplateManager{set: set}
}

// Render renders a template with the given context
func (tm *TemplateManager) Render(templateName string, context map[string]interface{}) (string, error) {
	template, err := tm.set.GetTemplate(templateName)
	if err != nil {
		return "", err
	}

	var buf strings.Builder
	if err := template.Execute(&buf, nil, context); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// RenderWithLayout renders a template with layout
func (tm *TemplateManager) RenderWithLayout(templateName string, context map[string]interface{}) (string, error) {
	content, err := tm.Render(templateName, context)
	if err != nil {
		return "", err
	}

	layoutContext := make(map[string]interface{})
	for k, v := range context {
		layoutContext[k] = v
	}
	layoutContext["main"] = content

	return tm.Render("layout", layoutContext)
}
