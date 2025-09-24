package fragments

import (
	"strings"
)

// Fragment represents a code fragment with optional imports
type Fragment struct {
	Code    string
	Imports map[string][]string // module -> []imports
}

// PyFragment represents a fragment with multiple renders (for fields)
type PyFragment struct {
	Renders []string
	Imports map[string][]string // module -> []imports
}

// NewPyFragment creates a new PyFragment
func NewPyFragment(renders []string) PyFragment {
	return PyFragment{
		Renders: renders,
		Imports: make(map[string][]string),
	}
}

// AddImport adds an import to the PyFragment
func (pf *PyFragment) AddImport(module string, imp string) {
	if pf.Imports[module] == nil {
		pf.Imports[module] = []string{}
	}
	pf.Imports[module] = append(pf.Imports[module], imp)
}

// NewFragment creates a new fragment
func NewFragment(code string) Fragment {
	return Fragment{
		Code:    code,
		Imports: make(map[string][]string),
	}
}

// AddImport adds an import to the fragment
func (f *Fragment) AddImport(module string, imp string) {
	if f.Imports[module] == nil {
		f.Imports[module] = []string{}
	}
	f.Imports[module] = append(f.Imports[module], imp)
}

// MergeFragments merges multiple fragments
func MergeFragments(fragments []Fragment, mergeFn func([]string) string) Fragment {
	if len(fragments) == 0 {
		return NewFragment("")
	}

	codes := make([]string, len(fragments))
	allImports := make(map[string][]string)

	for i, frag := range fragments {
		codes[i] = frag.Code
		for module, imports := range frag.Imports {
			if allImports[module] == nil {
				allImports[module] = []string{}
			}
			allImports[module] = append(allImports[module], imports...)
		}
	}

	result := NewFragment(mergeFn(codes))
	result.Imports = allImports
	return result
}

// MergeCodecs merges codec fragments
func MergeCodecs(fragments []Fragment) Fragment {
	return MergeFragments(fragments, func(codes []string) string {
		return strings.Join(codes, ", ")
	})
}

// MergeTypes merges type fragments
func MergeTypes(fragments []Fragment) Fragment {
	return MergeFragments(fragments, func(codes []string) string {
		return strings.Join(codes, " | ")
	})
}

// MergeValues merges value fragments
func MergeValues(fragments []Fragment) Fragment {
	return MergeFragments(fragments, func(codes []string) string {
		return strings.Join(codes, "\n")
	})
}
