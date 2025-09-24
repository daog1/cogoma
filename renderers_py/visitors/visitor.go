package visitors

import (
	"fmt"
	"strings"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/templates"
	"github.com/daog1/cogoma/visitors"
	"go.uber.org/zap"
)

// GlobalFragmentScope holds global scope for fragment rendering
type GlobalFragmentScope struct {
	GenType             string
	TypeManifestVisitor *TypeManifestVisitor
}

// BaseVisitor provides a default implementation of Visitor
type BaseVisitor struct{}

func (v *BaseVisitor) VisitRoot(node *node_types.RootNode) RenderMap {
	return nil
}

func (v *BaseVisitor) VisitProgram(node node_types.ProgramNode) RenderMap {
	return nil
}

func (v *BaseVisitor) VisitAccount(node node_types.AccountNode) RenderMap {
	return nil
}

func (v *BaseVisitor) VisitInstruction(node node_types.InstructionNode) RenderMap {
	return nil
}

func (v *BaseVisitor) VisitPda(node node_types.PdaNode) RenderMap {
	return nil
}

func (v *BaseVisitor) VisitError(node node_types.ErrorNode) RenderMap {
	return nil
}

// VisitPda implements the PDA node visitor
func (v *RenderVisitor) VisitPda(node node_types.PdaNode) RenderMap {
	renderMap := NewFileRenderMap()

	findFunctions := v.generateFindFunctions(node)
	imports := v.collectPdaImports(node)

	context := map[string]interface{}{
		"pda":           node,
		"findFunctions": findFunctions,
		"imports":       imports,
	}

	templateManager := templates.NewTemplateManager()
	content, err := templateManager.Render("pdasPage", context)
	if err != nil {
		return nil
	}

	renderMap.Add(fmt.Sprintf("pdas/%s.py", node.GetName()), content)
	return renderMap
}

// VisitError implements the error node visitor
func (v *RenderVisitor) VisitError(node node_types.ErrorNode) RenderMap {
	renderMap := NewFileRenderMap()

	context := map[string]interface{}{
		"error": node,
	}

	templateManager := templates.NewTemplateManager()
	content, err := templateManager.Render("errorsPage", context)
	if err != nil {
		return nil
	}

	renderMap.Add(fmt.Sprintf("errors/%s.py", node.GetName()), content)
	return renderMap
}

// generateFindFunctions generates find functions for a PDA
func (v *RenderVisitor) generateFindFunctions(pda node_types.PdaNode) []string {
	var functions []string

	// Generate the main find function
	funcName := fmt.Sprintf("find_%s", pda.GetName())
	params := []string{}
	seedCalls := []string{}

	for _, seed := range pda.GetSeeds() {
		switch s := seed.(type) {
		case *node_types.VariablePdaSeedNode:
			paramName := s.Name
			params = append(params, fmt.Sprintf("%s: %s", paramName, v.getPythonType(s.Type)))
			seedCalls = append(seedCalls, fmt.Sprintf("bytes(\"%s\", \"utf-8\") + %s", paramName, paramName))
		case *node_types.ConstantPdaSeedNode:
			// Handle constant seeds - these are fixed values
			seedCalls = append(seedCalls, v.getConstantSeedValue(s))
		}
	}

	paramStr := strings.Join(params, ", ")
	if paramStr != "" {
		paramStr = ", " + paramStr
	}

	seedStr := strings.Join(seedCalls, ", ")

	function := fmt.Sprintf(`
def %s(program_id: SolPubkey%s) -> typing.Tuple[SolPubkey, int]:
    \"\"\"Find the PDA address for %s\"\"\"
    seeds = [%s]
    return SolPubkey.find_program_address(seeds, program_id)
`, funcName, paramStr, pda.GetName(), seedStr)

	functions = append(functions, function)

	return functions
}

// getPythonType converts a type node to Python type string
func (v *RenderVisitor) getPythonType(typeNode node_types.TypeNode) string {
	switch t := typeNode.(type) {
	case *node_types.PublicKeyTypeNode:
		return "SolPubkey"
	case *node_types.NumberTypeNode:
		switch t.Format {
		case "u8":
			return "int"
		case "u16":
			return "int"
		case "u32":
			return "int"
		case "u64":
			return "int"
		case "i8":
			return "int"
		case "i16":
			return "int"
		case "i32":
			return "int"
		case "i64":
			return "int"
		default:
			return "int"
		}
	case *node_types.StringTypeNode:
		return "str"
	case *node_types.BytesTypeNode:
		return "bytes"
	default:
		return "typing.Any"
	}
}

// getConstantSeedValue gets the value for a constant seed
func (v *RenderVisitor) getConstantSeedValue(seed *node_types.ConstantPdaSeedNode) string {
	// This is a simplified implementation - in practice, you'd need to handle different value types
	return "b\"constant_seed\""
}

// collectPdaImports collects imports needed for PDA functions
func (v *RenderVisitor) collectPdaImports(pda node_types.PdaNode) map[string][]string {
	imports := make(map[string][]string)

	// Add basic imports
	imports["typing"] = []string{"Tuple"}
	imports["solders.pubkey"] = []string{"Pubkey as SolPubkey"}

	return imports
}

// RenderVisitor creates a visitor for rendering Python code
type RenderVisitor struct {
	BaseVisitor
	options             *common.RenderOptions
	programNode         node_types.ProgramNode // Store current program node
	typeManifestVisitor *TypeManifestVisitor
	logger              *zap.Logger
}

// NewRenderVisitor creates a new render visitor
func NewRenderVisitor(options *common.RenderOptions, logger *zap.Logger) *RenderVisitor {
	if options == nil {
		options = &common.RenderOptions{
			DeleteFolderBeforeRendering: func() *bool { b := true; return &b }(),
		}
	}
	return &RenderVisitor{
		options: options,
		logger:  logger,
	}
}

// SetProgramNode sets the program node for the visitor (used for testing)
func (v *RenderVisitor) SetProgramNode(program node_types.ProgramNode) {
	v.programNode = program
}

// renderTemplate is a helper function for rendering templates with error handling
func (v *RenderVisitor) renderTemplate(templateName string, context map[string]interface{}, filePath, nodeName string) RenderMap {
	renderMap := NewFileRenderMap()

	templateManager := templates.NewTemplateManager()
	content, err := templateManager.Render(templateName, context)
	if err != nil {
		// Log error and fallback to simple content
		v.logger.Error("Error rendering template", zap.String("templateName", templateName), zap.String("nodeName", nodeName), zap.Error(err))
		content = fmt.Sprintf("# Template: %s\n# Node: %s\n# Error: %v\n", templateName, nodeName, err)
		renderMap.Add(filePath, content)
		return renderMap
	}

	renderMap.Add(filePath, content)
	return renderMap
}

// VisitRoot implements the root node visitor
func (v *RenderVisitor) VisitRoot(node *node_types.RootNode) RenderMap {
	renderMap := NewFileRenderMap()

	// Visit main program
	programMap := v.VisitProgram(node.Program)
	if programMap != nil {
		// Merge render maps
		for path, content := range programMap.(*FileRenderMap).files {
			renderMap.Add(path, content)
		}
	}

	// Visit additional programs
	for _, program := range node.AdditionalPrograms {
		programMap := v.VisitProgram(program)
		if programMap != nil {
			// Merge render maps
			for path, content := range programMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	return renderMap
}

// VisitProgram implements the program node visitor
func (v *RenderVisitor) VisitProgram(node node_types.ProgramNode) RenderMap {
	renderMap := NewFileRenderMap()

	// Store program node for type resolution
	v.programNode = node

	// Initialize type manifest visitor
	v.typeManifestVisitor = NewTypeManifestVisitor(&TypeManifestOptions{
		ProgramNode:   node,
		GetImportFrom: DefaultGetImportFrom,
		Linkables:     visitors.NewLinkableDictionary(),
		Stack:         visitors.NewNodeStack(),
		Logger:        v.logger,
	})

	// Visit all accounts
	for _, account := range node.GetAccounts() {
		accountMap := v.VisitAccount(account)
		if accountMap != nil {
			for path, content := range accountMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	// Visit all instructions
	for _, instruction := range node.GetInstructions() {
		instructionMap := v.VisitInstruction(instruction)
		if instructionMap != nil {
			for path, content := range instructionMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	// Visit all defined types
	for _, definedType := range node.GetDefinedTypes() {
		definedTypeMap := v.VisitDefinedType(definedType)
		if definedTypeMap != nil {
			for path, content := range definedTypeMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	// Visit all PDAs
	for _, pda := range node.GetPdas() {
		pdaMap := v.VisitPda(pda)
		if pdaMap != nil {
			for path, content := range pdaMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	// Visit all errors
	for _, err := range node.GetErrors() {
		errorMap := v.VisitError(err)
		if errorMap != nil {
			for path, content := range errorMap.(*FileRenderMap).files {
				renderMap.Add(path, content)
			}
		}
	}

	// Generate combined error file if there are errors
	if len(node.GetErrors()) > 0 {
		v.generateCombinedErrorFile(renderMap, node)
	}

	// Generate program ID file
	v.generateProgramIdFile(renderMap, node)

	// Generate index files
	v.generateIndexFiles(renderMap, node)

	return renderMap
}

// generateIndexFiles generates index files for the program
func (v *RenderVisitor) generateIndexFiles(renderMap *FileRenderMap, program node_types.ProgramNode) {
	// Generate accounts index
	if len(program.GetAccounts()) > 0 {
		context := map[string]interface{}{
			"accountsToExport": program.GetAccounts(),
		}
		templateManager := templates.NewTemplateManager()
		content, err := templateManager.Render("accountsIndex", context)
		if err == nil {
			renderMap.Add("accounts/__init__.py", content)
		}
	}

	// Generate instructions index
	if len(program.GetInstructions()) > 0 {
		context := map[string]interface{}{
			"instructionsToExport": program.GetInstructions(),
		}
		templateManager := templates.NewTemplateManager()
		content, err := templateManager.Render("instructionsIndex", context)
		if err == nil {
			renderMap.Add("instructions/__init__.py", content)
		}
	}

	// Generate defined types index
	if len(program.GetDefinedTypes()) > 0 {
		context := map[string]interface{}{
			"definedTypesToExport": program.GetDefinedTypes(),
		}
		templateManager := templates.NewTemplateManager()
		content, err := templateManager.Render("definedTypesIndex", context)
		if err == nil {
			renderMap.Add("types/__init__.py", content)
		}
	}

	// Generate PDAs index
	if len(program.GetPdas()) > 0 {
		context := map[string]interface{}{
			"pdasToExport": program.GetPdas(),
		}
		templateManager := templates.NewTemplateManager()
		content, err := templateManager.Render("pdasIndex", context)
		if err == nil {
			renderMap.Add("pdas/__init__.py", content)
		}
	}

	// Generate errors index
	if len(program.GetErrors()) > 0 {
		context := map[string]interface{}{
			"errorsToExport": program.GetErrors(),
		}
		templateManager := templates.NewTemplateManager()
		content, err := templateManager.Render("errorsIndex", context)
		if err == nil {
			renderMap.Add("errors/__init__.py", content)
		}
	}
}

// generateCombinedErrorFile generates the combined error file for a program
func (v *RenderVisitor) generateCombinedErrorFile(renderMap *FileRenderMap, program node_types.ProgramNode) {
	context := map[string]interface{}{
		"program": program,
		"errors":  program.GetErrors(),
	}
	templateManager := templates.NewTemplateManager()
	content, err := templateManager.Render("errorsCombinedPage", context)
	if err == nil {
		fileName := string(node_types.ToCamelCase(program.GetName())) + ".py"
		renderMap.Add("errors/"+fileName, content)
	}
}

// generateProgramIdFile generates the program ID file
func (v *RenderVisitor) generateProgramIdFile(renderMap *FileRenderMap, program node_types.ProgramNode) {
	programName := strings.ToUpper(string(program.GetName()))
	programAddressName := programName + "_PROGRAM_ADDRESS"
	context := map[string]interface{}{
		"program":            program,
		"programName":        programName,
		"programAddressName": programAddressName,
	}
	templateManager := templates.NewTemplateManager()
	content, err := templateManager.Render("programsPage", context)
	if err == nil {
		renderMap.Add("program_id.py", content)
	}
}
