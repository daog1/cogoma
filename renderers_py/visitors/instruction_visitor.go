package visitors

import (
	"fmt"
	"strings"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/fragments"
	"github.com/daog1/cogoma/renderers_py/utils"
	"go.uber.org/zap"
)

// VisitInstruction implements the instruction node visitor
func (v *RenderVisitor) VisitInstruction(node node_types.InstructionNode) RenderMap {
	renderMap := NewFileRenderMap()

	// Create type manifest visitor for argument processing
	typeManifestVisitor := NewTypeManifestVisitor(&TypeManifestOptions{
		ParentName:    string(node_types.ToPascalCase(node.GetName())),
		GetImportFrom: DefaultGetImportFrom,
		ProgramNode:   v.programNode, // Pass program node for type resolution
		Logger:        v.logger,
	})

	// Collect argument details for template
	var argumentImports map[string]map[string]bool = make(map[string]map[string]bool)
	var processedArgs []fragments.ProcessedField

	for _, arg := range node.GetArguments() {
		argManifest, err := typeManifestVisitor.Visit(arg.GetType())
		if err != nil {
			// Log error but continue processing other arguments
			v.logger.Warn("Failed to process argument in instruction", zap.String("argName", arg.GetName()), zap.String("instructionName", string(node.GetName())), zap.Error(err))
			continue
		}

		processedArgs = append(processedArgs, fragments.ProcessedField{
			FieldName:  arg.GetName(),
			PyType:     argManifest.PyType.Code,
			BorshType:  argManifest.BorshType.Code,
			PyJSONType: argManifest.PyJSONType.Code,
		})

		// Merge imports
		utils.MergeImports(argumentImports, argManifest.BorshType.Imports)
		utils.MergeImports(argumentImports, argManifest.PyType.Imports)
	}

	// Generate fragments
	argsCtx := fragments.FieldContext{Fields: processedArgs}
	argsToPy := fragments.GetArgsToPy(argsCtx)
	argsToLayout := fragments.GetArgsToLayout(argsCtx)
	argsToJSONEncodable := fragments.GetArgsToJSONEncodable(argsCtx)

	// Convert imports to expected format
	finalArgumentImports := make(map[string][]string)
	for module, impSet := range argumentImports {
		var impList []string
		for imp := range impSet {
			impList = append(impList, imp)
		}
		finalArgumentImports[module] = impList
	}

	// Join imports into strings
	argumentImportsStr := make(map[string]string)
	for module, imps := range finalArgumentImports {
		argumentImportsStr[module] = strings.Join(imps, ", ")
	}

	// Prepare template context
	context := map[string]interface{}{
		"instructionName":          string(node_types.ToCamelCase(node.GetName())),
		"accounts":                 node.GetAccounts(),
		"arguments":                node.GetArguments(),
		"argumentImports":          argumentImportsStr,
		"instructionDiscriminator": v.formatDiscriminatorBytes(node.GetRawDiscriminator()),
		"argsToPy":                 argsToPy.Code,
		"argsToLayout":             argsToLayout.Code,
		"argsToJSONEncodable":      argsToJSONEncodable.Code,
	}

	// Add program address name
	programAddressName := "SYSTEM_PROGRAM_ADDRESS" // default fallback for system program
	if v.programNode != nil {
		programName := strings.ToUpper(string(v.programNode.GetName()))
		programAddressName = programName + "_PROGRAM_ADDRESS"
	}
	context["programAddressName"] = programAddressName

	// Render the instruction page
	fileName := string(node_types.ToCamelCase(node.GetName())) + ".py"
	templateRenderMap := v.renderTemplate("instructionsPage", context, "instructions/"+fileName, string(node.GetName()))

	// Basic validation - check if content contains expected elements
	if fileRenderMap, ok := templateRenderMap.(*FileRenderMap); ok && len(fileRenderMap.files) > 0 {
		content := fileRenderMap.files["instructions/"+fileName]
		expectedFuncName := "def " + string(node_types.ToPascalCase(node.GetName()))
		if !strings.Contains(content, expectedFuncName) {
			v.logger.Warn("Generated instruction may be malformed", zap.String("nodeName", string(node.GetName())))
		}
		expectedClassName := "class " + string(node_types.ToPascalCase(node.GetName())) + "Args"
		if !strings.Contains(content, expectedClassName) {
			v.logger.Warn("Generated instruction Args class may be malformed", zap.String("nodeName", string(node.GetName())))
		}
	}

	return templateRenderMap

	return renderMap
}

// formatDiscriminatorBytes formats raw bytes as \x escapes for Python strings
func (v *RenderVisitor) formatDiscriminatorBytes(bytes []byte) string {
	if len(bytes) == 0 {
		return ""
	}
	var parts []string
	for _, b := range bytes {
		parts = append(parts, fmt.Sprintf("\\x%02x", b))
	}
	return strings.Join(parts, "")
}
