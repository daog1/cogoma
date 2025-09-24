package visitors

import (
	"fmt"
	"strings"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/fragments"
	"github.com/daog1/cogoma/renderers_py/utils"
	"github.com/daog1/cogoma/visitors"
	"go.uber.org/zap"
)

// TypeManifestVisitor handles type manifest generation
type TypeManifestVisitor struct {
	ParentName    string
	ParentSize    *node_types.NumberTypeNode
	GetImportFrom func(node node_types.Node) string
	Errors        []error
	Linkables     *visitors.LinkableDictionary
	Stack         *visitors.NodeStack
	ProgramNode   node_types.ProgramNode // Program node for type resolution
	logger        *zap.Logger
}

// TypeManifestOptions defines options for the type manifest visitor
type TypeManifestOptions struct {
	ParentName    string
	ParentSize    *node_types.NumberTypeNode
	GetImportFrom func(node node_types.Node) string
	Linkables     *visitors.LinkableDictionary
	Stack         *visitors.NodeStack
	ProgramNode   node_types.ProgramNode // Add program node for type resolution
	Logger        *zap.Logger
}

// NewTypeManifestVisitor creates a new type manifest visitor
func NewTypeManifestVisitor(options *TypeManifestOptions) *TypeManifestVisitor {
	if options == nil {
		options = &TypeManifestOptions{}
	}

	if options.Linkables == nil {
		options.Linkables = visitors.NewLinkableDictionary()
	}

	if options.Stack == nil {
		options.Stack = visitors.NewNodeStack()
	}

	return &TypeManifestVisitor{
		ParentName:    options.ParentName,
		ParentSize:    options.ParentSize,
		GetImportFrom: options.GetImportFrom,
		Errors:        make([]error, 0),
		Linkables:     options.Linkables,
		Stack:         options.Stack,
		ProgramNode:   options.ProgramNode,
		logger:        options.Logger,
	}
}

// DefaultGetImportFrom provides default import resolution
func DefaultGetImportFrom(node node_types.Node) string {
	switch n := node.(type) {
	case *node_types.DefinedTypeLinkNode:
		return fmt.Sprintf("generatedTypes/%s", string(node_types.ToKebabCase(n.GetName())))
	case *node_types.AccountLinkNode:
		return fmt.Sprintf("generatedAccounts/%s", string(node_types.ToKebabCase(n.GetName())))
	case *node_types.InstructionLinkNode:
		return fmt.Sprintf("generatedInstructions/%s", string(node_types.ToKebabCase(n.GetName())))
	default:
		return "unknown"
	}
}

// VisitAccount visits an account node
func (v *TypeManifestVisitor) VisitAccount(node node_types.AccountNode) (*common.TypeManifest, error) {
	originalParentName := v.ParentName
	v.ParentName = string(node_types.ToPascalCase(node.GetName()))

	manifest, err := v.Visit(node.GetData())
	if err != nil {
		return nil, err
	}

	v.ParentName = originalParentName
	return manifest, nil
}

// VisitDefinedType visits a defined type node
func (v *TypeManifestVisitor) VisitDefinedType(node node_types.DefinedTypeNode) (*common.TypeManifest, error) {
	originalParentName := v.ParentName
	v.ParentName = string(node_types.ToPascalCase(node.GetName()))

	manifest, err := v.Visit(node.GetType())
	if err != nil {
		return nil, err
	}

	v.ParentName = originalParentName
	return manifest, nil
}

// VisitDefinedTypeLinkNode visits a defined type link node
func (v *TypeManifestVisitor) VisitDefinedTypeLinkNode(node *node_types.DefinedTypeLinkNode) (*common.TypeManifest, error) {
	typeName := string(node_types.ToPascalCase(node.GetName()))
	v.logger.Debug("Resolving defined type link", zap.String("typeName", typeName))

	importMap := make(map[string][]string)

	// Try to resolve the actual defined type from the program
	if v.ProgramNode != nil {
		v.logger.Debug("Program node available", zap.Int("definedTypesCount", len(v.ProgramNode.GetDefinedTypes())))
		for _, definedType := range v.ProgramNode.GetDefinedTypes() {
			v.logger.Debug("Checking defined type", zap.String("definedTypeName", string(definedType.GetName())), zap.String("nodeName", string(node.GetName())))
			if string(definedType.GetName()) == string(node.GetName()) {
				v.logger.Debug("Found matching defined type", zap.String("nodeName", string(node.GetName())))
				// Found the defined type, determine the correct pyType
				var pyType string
				var isEnum bool
				module := string(node_types.ToCamelCase(node.GetName()))
				switch definedType.GetType().(type) {
				case *node_types.EnumTypeNode:
					pyType = fmt.Sprintf("%sKind", typeName)
					isEnum = true
				default:
					pyType = typeName
					isEnum = false
				}

				fullPyType := fmt.Sprintf("%s.%s", module, pyType)
				importMap["."] = []string{module}

				// Get the borsh type by visiting the defined type
				manifest, err := v.Visit(definedType.GetType())
				if err != nil {
					v.logger.Warn("Failed to resolve defined type", zap.String("nodeName", string(node.GetName())), zap.Error(err))
					// Fall back to basic type if resolution fails
					break
				}

				// Override the pyType with the correct one
				manifest.PyType = fragments.Fragment{Code: fullPyType, Imports: importMap}
				if isEnum {
					manifest.PyJSONType = fragments.Fragment{Code: fmt.Sprintf("%s.%sJSON", module, typeName), Imports: importMap}
				} else {
					manifest.PyJSONType = fragments.Fragment{Code: fmt.Sprintf("%sJSON", fullPyType), Imports: importMap}
				}
				manifest.IsEnum = isEnum

				// For defined types, use module.layout as borshType
				layoutRef := fmt.Sprintf("%s.layout", module)
				manifest.BorshType = fragments.Fragment{Code: layoutRef, Imports: importMap}

				// Set FromDecode and FromJSON for defined types
				if isEnum {
					manifest.FromDecode = fragments.Fragment{Code: fmt.Sprintf("%s.from_decoded({{name}})", module), Imports: importMap}
					manifest.FromJSON = fragments.Fragment{Code: fmt.Sprintf("%s.from_json({{name}})", module), Imports: importMap}
					manifest.ToEncode = fragments.Fragment{Code: "{{name}}.to_encodable()", Imports: importMap}
					manifest.ToJSON = fragments.Fragment{Code: "{{name}}.to_json()", Imports: importMap}
				} else {
					// For struct types, call the appropriate methods
					manifest.FromDecode = fragments.Fragment{Code: fmt.Sprintf("%s.from_decoded({{name}})", module), Imports: importMap}
					manifest.FromJSON = fragments.Fragment{Code: fmt.Sprintf("%s.from_json({{name}})", module), Imports: importMap}
					manifest.ToEncode = fragments.Fragment{Code: "{{name}}.to_encodable()", Imports: importMap}
					manifest.ToJSON = fragments.Fragment{Code: "{{name}}.to_json()", Imports: importMap}
				}

				// Merge imports
				for module, imports := range manifest.BorshType.Imports {
					if importMap[module] == nil {
						importMap[module] = []string{}
					}
					importMap[module] = append(importMap[module], imports...)
				}
				for module, imports := range manifest.PyType.Imports {
					if importMap[module] == nil {
						importMap[module] = []string{}
					}
					importMap[module] = append(importMap[module], imports...)
				}
				return manifest, nil
			}
		}
		v.logger.Warn("Defined type not found in program", zap.String("nodeName", string(node.GetName())))
	} else {
		v.logger.Warn("Program node not available for type resolution")
	}

	// Fallback: assume it's a simple type (this should be improved)
	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: "borsh.U8", Imports: importMap}, // Default fallback
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      true,
		PyJSONType:  fragments.Fragment{Code: typeName, Imports: importMap},
		PyType:      fragments.Fragment{Code: typeName, Imports: importMap},
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// Visit visits a node and returns its type manifest
func (v *TypeManifestVisitor) Visit(node node_types.Node) (*common.TypeManifest, error) {
	// Push the node to the stack
	v.Stack.Push(node)

	// Ensure we pop the node when we're done
	defer v.Stack.Pop()

	// Handle different node types
	switch n := node.(type) {
	case node_types.AccountNode:
		return v.VisitAccount(n)
	case node_types.DefinedTypeNode:
		return v.VisitDefinedType(n)
	case *node_types.DefinedTypeLinkNode:
		return v.VisitDefinedTypeLinkNode(n)
	case *node_types.NumberTypeNode:
		return v.VisitNumberType(n)
	case *node_types.StringTypeNode:
		return v.VisitStringType(n)
	case *node_types.BooleanTypeNode:
		return v.VisitBooleanType(n)
	case *node_types.PublicKeyTypeNode:
		return v.VisitPublicKeyType(n)
	case *node_types.ArrayTypeNode:
		return v.VisitArrayType(n)
	case *node_types.OptionTypeNode:
		return v.VisitOptionType(n)
	case *node_types.FixedSizeTypeNode:
		return v.VisitFixedSizeType(n)
	case *node_types.HiddenPrefixTypeNode:
		return v.VisitHiddenPrefixType(n)
	case *node_types.HiddenSuffixTypeNode:
		return v.VisitHiddenSuffixType(n)
	case *node_types.SizePrefixTypeNode:
		return v.VisitSizePrefixType(n)
		// case *node_types.EnumTypeNode:
		// 	return v.VisitEnumType(n)
	case *node_types.StructTypeNode:
		return v.VisitStructType(n)
	default:
		manifest := &common.TypeManifest{
			BorshType:   fragments.NewFragment("borsh.Any"),
			FromDecode:  fragments.NewFragment("obj"),
			FromJSON:    fragments.NewFragment("obj"),
			IsEncodable: false,
			IsEnum:      false,
			PyJSONType:  fragments.NewFragment("typing.Any"),
			PyType:      fragments.NewFragment("typing.Any"),
			ToEncode:    fragments.NewFragment("self.value"),
			ToJSON:      fragments.NewFragment("self.value"),
			Value:       fragments.NewFragment(""),
		}
		return manifest, nil
	}
}

// VisitNumberType visits a number type node
func (v *TypeManifestVisitor) VisitNumberType(node *node_types.NumberTypeNode) (*common.TypeManifest, error) {
	if node.Endian != node_types.EndiannessLittleEndian {
		err := fmt.Errorf("number endianness not supported: %s", node.Endian)
		v.Errors = append(v.Errors, err)
		return nil, err
	}

	var borshType, pyType string
	switch node.Format {
	case node_types.NumberFormatU8, node_types.NumberFormatU16, node_types.NumberFormatU32, node_types.NumberFormatU64, node_types.NumberFormatU128, node_types.NumberFormatI8,
		node_types.NumberFormatI16, node_types.NumberFormatI32, node_types.NumberFormatI64, node_types.NumberFormatI128:
		borshType = fmt.Sprintf("borsh.%s", string(node_types.ToTitleCase(string(node.Format))))
		pyType = "int"
	case node_types.NumberFormatF32:
		borshType = "construct.Float32l"
		pyType = "float"
	case node_types.NumberFormatF64:
		borshType = "construct.Float64l"
		pyType = "float"
	default:
		return nil, fmt.Errorf("unsupported number format: %s", node.Format)
	}

	importMap := make(map[string][]string)
	if borshType == "construct.Float32l" || borshType == "construct.Float64l" {
		importMap["construct"] = []string{"Float32l", "Float64l"}
	} else {
		importMap["borsh_construct"] = []string{"borsh"}
	}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.NewFragment("int"),
		PyType:      fragments.NewFragment(pyType),
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitStringType visits a string type node
func (v *TypeManifestVisitor) VisitStringType(node *node_types.StringTypeNode) (*common.TypeManifest, error) {
	return &common.TypeManifest{
		BorshType:   fragments.NewFragment("borsh.String"),
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.NewFragment("str"),
		PyType:      fragments.NewFragment("str"),
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitBooleanType visits a boolean type node
func (v *TypeManifestVisitor) VisitBooleanType(node *node_types.BooleanTypeNode) (*common.TypeManifest, error) {
	return &common.TypeManifest{
		BorshType:   fragments.NewFragment("borsh.Bool"),
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.NewFragment("bool"),
		PyType:      fragments.NewFragment("bool"),
		ToEncode:    fragments.NewFragment("self.value"),
		ToJSON:      fragments.NewFragment("self.value"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitPublicKeyType visits a public key type node
func (v *TypeManifestVisitor) VisitPublicKeyType(node *node_types.PublicKeyTypeNode) (*common.TypeManifest, error) {
	importMap := make(map[string][]string)
	importMap["solana.publickey"] = []string{"PublicKey"}
	importMap["anchorpy.borsh_extension"] = []string{"BorshPubkey"}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: "BorshPubkey", Imports: importMap},
		FromJSON:    fragments.NewFragment("SolPubkey.from_string(obj)"),
		FromDecode:  fragments.NewFragment("{{name}}"),
		IsEnum:      false,
		IsEncodable: false,
		PyType:      fragments.Fragment{Code: "SolPubkey", Imports: importMap},
		PyJSONType:  fragments.NewFragment("str"),
		ToEncode:    fragments.NewFragment("self.value"),
		ToJSON:      fragments.NewFragment("str({{name}})"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitArrayType visits an array type node
func (v *TypeManifestVisitor) VisitArrayType(node *node_types.ArrayTypeNode) (*common.TypeManifest, error) {
	itemManifest, err := v.Visit(node.Item)
	if err != nil {
		return nil, err
	}

	borshType := fmt.Sprintf("borsh.Vec(%s)", itemManifest.BorshType.Code)
	pyType := fmt.Sprintf("list[%s]", itemManifest.PyType.Code)
	pyJSONType := fmt.Sprintf("list[%s]", itemManifest.PyJSONType.Code)

	importMap := make(map[string][]string)
	for module, imports := range itemManifest.BorshType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyJSONType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}

	fromDecodeStr := "{{name}}"
	fromJSONStr := "{{name}}"
	toEncodeStr := "self.value"
	toJSONStr := "self.value"

	if itemManifest.IsEncodable {
		// For complex types, extract module name from "module.Type"
		var moduleName string
		if strings.Contains(itemManifest.PyType.Code, ".") {
			parts := strings.Split(itemManifest.PyType.Code, ".")
			moduleName = parts[0]
		} else {
			moduleName = itemManifest.PyType.Code
		}

		fromDecodeItemStr := fmt.Sprintf("%s.from_decoded(item)", moduleName)
		fromDecodeStr = fmt.Sprintf("list(map(lambda item: %s, {{name}}))", fromDecodeItemStr)

		fromJSONStr = fmt.Sprintf("list(map(lambda item: %s.from_json(item), {{name}}))", moduleName)
		toEncodeStr = "list(map(lambda item: item.to_encodable(), self.value))"
		toJSONStr = "list(map(lambda item: item.to_json(), self.value))"
	} else {
		// For primitive types, just convert to list
		fromDecodeStr = "list({{name}})"
		fromJSONStr = "list({{name}})"
	}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
		FromDecode:  fragments.Fragment{Code: fromDecodeStr, Imports: importMap},
		FromJSON:    fragments.Fragment{Code: fromJSONStr, Imports: importMap},
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: pyJSONType, Imports: importMap},
		PyType:      fragments.Fragment{Code: pyType, Imports: importMap},
		ToEncode:    fragments.Fragment{Code: toEncodeStr, Imports: importMap},
		ToJSON:      fragments.Fragment{Code: toJSONStr, Imports: importMap},
		Value:       fragments.Fragment{Code: "[]", Imports: importMap},
	}, nil
}

// VisitOptionType visits an option type node
func (v *TypeManifestVisitor) VisitOptionType(node *node_types.OptionTypeNode) (*common.TypeManifest, error) {
	itemManifest, err := v.Visit(node.Item)
	if err != nil {
		return nil, err
	}

	borshType := fmt.Sprintf("borsh.Option(%s)", itemManifest.BorshType.Code)
	pyType := fmt.Sprintf("typing.Optional[%s]", itemManifest.PyType.Code)
	pyJSONType := fmt.Sprintf("typing.Optional[%s]", itemManifest.PyJSONType.Code)

	importMap := make(map[string][]string)
	for module, imports := range itemManifest.BorshType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyJSONType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
		FromDecode:  fragments.Fragment{Code: "{{name}}", Imports: importMap},
		FromJSON:    fragments.Fragment{Code: "{{name}}", Imports: importMap},
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: pyJSONType, Imports: importMap},
		PyType:      fragments.Fragment{Code: pyType, Imports: importMap},
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment("None"),
	}, nil
}

// VisitFixedSizeType visits a fixed size type node
func (v *TypeManifestVisitor) VisitFixedSizeType(node *node_types.FixedSizeTypeNode) (*common.TypeManifest, error) {
	itemManifest, err := v.Visit(node.Type)
	if err != nil {
		return nil, err
	}

	importMap := make(map[string][]string)
	for module, imports := range itemManifest.BorshType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}
	for module, imports := range itemManifest.PyJSONType.Imports {
		if importMap[module] == nil {
			importMap[module] = []string{}
		}
		importMap[module] = append(importMap[module], imports...)
	}

	// For simplicity, assume it's for bytes or string
	if itemManifest.PyType.Code == "bytes" {
		importMap["..shared"] = []string{"FixedSizeBytes"}
		borshType := fmt.Sprintf("FixedSizeBytes(%d)", node.Size)
		return &common.TypeManifest{
			BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
			FromDecode:  fragments.NewFragment("{{name}}"),
			FromJSON:    fragments.Fragment{Code: "bytes({{name}})", Imports: importMap},
			IsEncodable: false,
			IsEnum:      false,
			PyJSONType:  fragments.Fragment{Code: "list[int]", Imports: importMap},
			PyType:      fragments.Fragment{Code: "bytes", Imports: importMap},
			ToEncode:    fragments.NewFragment("{{name}}"),
			ToJSON:      fragments.Fragment{Code: "list({{name}})", Imports: importMap},
			Value:       fragments.NewFragment(""),
		}, nil
	} else if itemManifest.PyType.Code == "str" {
		importMap["..shared"] = []string{"FixedSizeString"}
		borshType := fmt.Sprintf("FixedSizeString(%d, \"utf8\")", node.Size)
		return &common.TypeManifest{
			BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
			FromDecode:  fragments.NewFragment("{{name}}"),
			FromJSON:    fragments.NewFragment("{{name}}"),
			IsEncodable: false,
			IsEnum:      false,
			PyJSONType:  fragments.Fragment{Code: "str", Imports: importMap},
			PyType:      fragments.Fragment{Code: "str", Imports: importMap},
			ToEncode:    fragments.NewFragment("{{name}}"),
			ToJSON:      fragments.NewFragment("{{name}}"),
			Value:       fragments.NewFragment(""),
		}, nil
	}

	// Fallback
	return itemManifest, nil
}

// VisitHiddenPrefixType visits a hidden prefix type node
func (v *TypeManifestVisitor) VisitHiddenPrefixType(node *node_types.HiddenPrefixTypeNode) (*common.TypeManifest, error) {
	importMap := make(map[string][]string)
	importMap["..shared"] = []string{"HiddenPrefixAdapter"}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: "HiddenPrefixAdapter", Imports: importMap},
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: "typing.Any", Imports: importMap},
		PyType:      fragments.Fragment{Code: "typing.Any", Imports: importMap},
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitHiddenSuffixType visits a hidden suffix type node
func (v *TypeManifestVisitor) VisitHiddenSuffixType(node *node_types.HiddenSuffixTypeNode) (*common.TypeManifest, error) {
	importMap := make(map[string][]string)
	importMap["..shared"] = []string{"HiddenSuffixAdapter"}

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: "HiddenSuffixAdapter", Imports: importMap},
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: "typing.Any", Imports: importMap},
		PyType:      fragments.Fragment{Code: "typing.Any", Imports: importMap},
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitSizePrefixType visits a size prefix type node
func (v *TypeManifestVisitor) VisitSizePrefixType(node *node_types.SizePrefixTypeNode) (*common.TypeManifest, error) {
	// For size prefix, we use borsh.String for strings
	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: "borsh.String", Imports: make(map[string][]string)},
		FromDecode:  fragments.NewFragment("{{name}}"),
		FromJSON:    fragments.NewFragment("{{name}}"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: "str", Imports: make(map[string][]string)},
		PyType:      fragments.Fragment{Code: "str", Imports: make(map[string][]string)},
		ToEncode:    fragments.NewFragment("{{name}}"),
		ToJSON:      fragments.NewFragment("{{name}}"),
		Value:       fragments.NewFragment(""),
	}, nil
}

// VisitStructType visits a struct type node
func (v *TypeManifestVisitor) VisitStructType(node *node_types.StructTypeNode) (*common.TypeManifest, error) {
	// For structs, we need to build the layout from fields
	var borshFields []string
	var pyFields []string
	importsMap := make(map[string]map[string]bool)

	for _, field := range node.Fields {
		fieldManifest, err := v.Visit(field.Type)
		if err != nil {
			return nil, err
		}
		borshFields = append(borshFields, fmt.Sprintf("\"%s\" / %s", field.Name, fieldManifest.BorshType.Code))
		pyFields = append(pyFields, fmt.Sprintf("    \"%s\": %s", field.Name, fieldManifest.PyType.Code))

		// Merge imports with deduplication
		utils.MergeImports(importsMap, fieldManifest.BorshType.Imports)
		utils.MergeImports(importsMap, fieldManifest.PyType.Imports)
		utils.MergeImports(importsMap, fieldManifest.PyJSONType.Imports)
	}

	// Convert to expected format
	importMap := make(map[string][]string)
	for module, impSet := range importsMap {
		var impList []string
		for imp := range impSet {
			impList = append(impList, imp)
		}
		importMap[module] = impList
	}

	borshType := fmt.Sprintf("borsh.CStruct(\n%s\n)", strings.Join(borshFields, ",\n"))

	return &common.TypeManifest{
		BorshType:   fragments.Fragment{Code: borshType, Imports: importMap},
		FromDecode:  fragments.NewFragment("obj"),
		FromJSON:    fragments.NewFragment("obj"),
		IsEncodable: false,
		IsEnum:      false,
		PyJSONType:  fragments.Fragment{Code: fmt.Sprintf("%sJSON", v.ParentName), Imports: importMap},
		PyType:      fragments.Fragment{Code: v.ParentName, Imports: importMap},
		ToEncode:    fragments.NewFragment("self.__dict__"),
		ToJSON:      fragments.NewFragment("self.__dict__"),
		Value:       fragments.NewFragment("{}"),
	}, nil
}
