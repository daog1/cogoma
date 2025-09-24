package common

import (
	"github.com/daog1/cogoma/renderers_py/fragments"
)

// RenderOptions defines options for rendering
type RenderOptions struct {
	DeleteFolderBeforeRendering *bool
	DependencyMap               map[string]string
	LinkOverrides               map[string]string
	NonScalarEnums              []string
	RenderParentInstructions    bool
	UseGranularImports          bool
}

// TypeManifest represents the manifest for a type
type TypeManifest struct {
	BorshType   fragments.Fragment
	FromDecode  fragments.Fragment
	FromJSON    fragments.Fragment
	IsEncodable bool
	IsEnum      bool
	PyJSONType  fragments.Fragment
	PyType      fragments.Fragment
	ToEncode    fragments.Fragment
	ToJSON      fragments.Fragment
	Value       fragments.Fragment
}

// NewTypeManifest creates a new TypeManifest
func NewTypeManifest() TypeManifest {
	return TypeManifest{
		BorshType:   fragments.NewFragment(""),
		FromDecode:  fragments.NewFragment(""),
		FromJSON:    fragments.NewFragment(""),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.NewFragment(""),
		PyType:      fragments.NewFragment(""),
		ToEncode:    fragments.NewFragment(""),
		ToJSON:      fragments.NewFragment(""),
		Value:       fragments.NewFragment(""),
	}
}

// MergeManifests merges multiple manifests
func MergeManifests(manifests []TypeManifest, options MergeOptions) TypeManifest {
	if len(manifests) == 0 {
		return NewTypeManifest()
	}

	result := NewTypeManifest()

	if options.MergeCodecs != nil {
		result.BorshType = fragments.MergeCodecs(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.BorshType }))
	} else {
		result.BorshType = fragments.NewFragment("")
	}

	if options.MergeTypes != nil {
		result.PyType = fragments.MergeTypes(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.PyType }))
		result.PyJSONType = fragments.MergeTypes(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.PyJSONType }))
		result.ToEncode = fragments.MergeTypes(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.ToEncode }))
	} else {
		result.PyType = fragments.NewFragment("")
		result.PyJSONType = fragments.NewFragment("")
		result.ToEncode = fragments.NewFragment("")
	}

	if options.MergeValues != nil {
		result.FromDecode = fragments.MergeValues(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.FromDecode }))
		result.FromJSON = fragments.MergeValues(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.FromJSON }))
		result.ToJSON = fragments.MergeValues(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.ToJSON }))
		result.Value = fragments.MergeValues(extractFragments(manifests, func(m TypeManifest) fragments.Fragment { return m.Value }))
	} else {
		result.FromDecode = fragments.NewFragment("")
		result.FromJSON = fragments.NewFragment("")
		result.ToJSON = fragments.NewFragment("")
		result.Value = fragments.NewFragment("")
	}

	return result
}

// MergeOptions for merging manifests
type MergeOptions struct {
	MergeCodecs func([]string) string
	MergeTypes  func([]string) string
	MergeValues func([]string) string
}

func extractFragments(manifests []TypeManifest, extractor func(TypeManifest) fragments.Fragment) []fragments.Fragment {
	result := make([]fragments.Fragment, len(manifests))
	for i, m := range manifests {
		result[i] = extractor(m)
	}
	return result
}
