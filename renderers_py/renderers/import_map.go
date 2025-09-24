package renderers

import (
	"fmt"
	"sort"
	"strings"
)

// ImportMap manages Python imports
type ImportMap struct {
	imports map[string]map[string]bool   // module -> set of imports
	aliases map[string]map[string]string // module -> name -> alias
}

// NewImportMap creates a new ImportMap
func NewImportMap() *ImportMap {
	return &ImportMap{
		imports: make(map[string]map[string]bool),
		aliases: make(map[string]map[string]string),
	}
}

// Add adds imports to a module
func (im *ImportMap) Add(module string, imports ...string) *ImportMap {
	if im.imports[module] == nil {
		im.imports[module] = make(map[string]bool)
	}
	for _, imp := range imports {
		im.imports[module][imp] = true
	}
	return im
}

// Remove removes imports from a module
func (im *ImportMap) Remove(module string, imports ...string) *ImportMap {
	if im.imports[module] == nil {
		return im
	}
	for _, imp := range imports {
		delete(im.imports[module], imp)
	}
	if len(im.imports[module]) == 0 {
		delete(im.imports, module)
	}
	return im
}

// MergeWith merges with other ImportMaps or Fragments
func (im *ImportMap) MergeWith(others ...interface{}) *ImportMap {
	for _, other := range others {
		switch o := other.(type) {
		case *ImportMap:
			for module, imports := range o.imports {
				for imp := range imports {
					im.Add(module, imp)
				}
			}
			for module, aliases := range o.aliases {
				for name, alias := range aliases {
					im.AddAlias(module, name, alias)
				}
			}
		}
	}
	return im
}

// AddAlias adds an alias for an import
func (im *ImportMap) AddAlias(module, name, alias string) *ImportMap {
	if im.aliases[module] == nil {
		im.aliases[module] = make(map[string]string)
	}
	im.aliases[module][name] = alias
	return im
}

// IsEmpty checks if the map is empty
func (im *ImportMap) IsEmpty() bool {
	return len(im.imports) == 0
}

// Resolve resolves imports with dependencies
func (im *ImportMap) Resolve(dependencies map[string]string, useGranularImports bool) map[string]map[string]bool {
	// Apply aliases
	aliased := make(map[string]map[string]bool)
	for module, imports := range im.imports {
		aliased[module] = make(map[string]bool)
		aliasMap := im.aliases[module]
		for imp := range imports {
			if alias, ok := aliasMap[imp]; ok {
				aliased[module][fmt.Sprintf("%s as %s", imp, alias)] = true
			} else {
				aliased[module][imp] = true
			}
		}
	}

	// Apply dependency mappings
	resolved := make(map[string]map[string]bool)
	for module, imports := range aliased {
		resolvedModule := module
		if dep, ok := dependencies[module]; ok {
			resolvedModule = dep
		}
		if resolved[resolvedModule] == nil {
			resolved[resolvedModule] = make(map[string]bool)
		}
		for imp := range imports {
			resolved[resolvedModule][imp] = true
		}
	}

	return resolved
}

// ToString converts the map to Python import statements
func (im *ImportMap) ToString(dependencies map[string]string, useGranularImports bool) string {
	resolved := im.Resolve(dependencies, useGranularImports)

	var lines []string
	var modules []string
	for module := range resolved {
		modules = append(modules, module)
	}
	sort.Slice(modules, func(i, j int) bool {
		a, b := modules[i], modules[j]
		aIsRelative := strings.HasPrefix(a, ".")
		bIsRelative := strings.HasPrefix(b, ".")
		if aIsRelative && !bIsRelative {
			return true
		}
		if !aIsRelative && bIsRelative {
			return false
		}
		return a < b
	})

	for _, module := range modules {
		imports := resolved[module]
		var importList []string
		for imp := range imports {
			importList = append(importList, imp)
		}
		sort.Strings(importList)

		line := im.formatModuleImports(module, importList)
		if line != "" {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

func (im *ImportMap) formatModuleImports(module string, imports []string) string {
	if len(imports) == 0 {
		return ""
	}

	if module == "" {
		// Direct imports like "import typing"
		var lines []string
		for _, imp := range imports {
			lines = append(lines, fmt.Sprintf("import %s", imp))
		}
		return strings.Join(lines, "\n")
	} else {
		// From imports like "from typing import ..."
		joined := strings.Join(imports, ", ")
		return fmt.Sprintf("from %s import %s", module, joined)
	}
}
