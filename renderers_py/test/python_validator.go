package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/daog1/cogoma/renderers_py/visitors"
)

// PythonCodeValidator validates generated Python code
type PythonCodeValidator struct {
	renderMap *visitors.FileRenderMap
	tempDir   string
}

// NewPythonCodeValidator creates a new Python code validator
func NewPythonCodeValidator(renderMap *visitors.FileRenderMap) *PythonCodeValidator {
	tempDir, _ := os.MkdirTemp("", "python_validation_*")
	return &PythonCodeValidator{
		renderMap: renderMap,
		tempDir:   tempDir,
	}
}

// Cleanup removes temporary files
func (v *PythonCodeValidator) Cleanup() {
	os.RemoveAll(v.tempDir)
}

// Contains checks if the generated file contains the expected content
func (v *PythonCodeValidator) Contains(filename, expected string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	if !strings.Contains(content, expected) {
		return fmt.Errorf("file %s does not contain expected content: %s", filename, expected)
	}

	return nil
}

// DoesNotContain checks if the generated file does not contain the expected content
func (v *PythonCodeValidator) DoesNotContain(filename, expected string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	if strings.Contains(content, expected) {
		return fmt.Errorf("file %s unexpectedly contains: %s", filename, expected)
	}

	return nil
}

// MatchesRegex checks if the generated file matches the expected regex pattern
func (v *PythonCodeValidator) MatchesRegex(filename, pattern string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	matched, err := regexp.MatchString(pattern, content)
	if err != nil {
		return fmt.Errorf("invalid regex pattern %s: %v", pattern, err)
	}

	if !matched {
		return fmt.Errorf("file %s does not match regex pattern: %s", filename, pattern)
	}

	return nil
}

// IsValidPython checks if the generated Python file has valid syntax
func (v *PythonCodeValidator) IsValidPython(filename string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	// Write content to temporary file
	tempFile := filepath.Join(v.tempDir, filepath.Base(filename))
	if err := os.WriteFile(tempFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %v", err)
	}

	// Run python -m py_compile to check syntax
	cmd := exec.Command("python3", "-m", "py_compile", tempFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("python syntax error in %s: %s", filename, string(output))
	}

	return nil
}

// ContainsImport checks if the file contains the expected import
func (v *PythonCodeValidator) ContainsImport(filename, module, importName string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	// Check for different import patterns
	patterns := []string{
		fmt.Sprintf("import %s", module),
		fmt.Sprintf("from %s import", module),
		fmt.Sprintf("from %s import.*%s", module, importName),
		fmt.Sprintf("import %s as", module),
	}

	found := false
	for _, pattern := range patterns {
		if strings.Contains(content, pattern) {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("file %s does not contain expected import from %s", filename, module)
	}

	return nil
}

// HasClass checks if the file contains a class with the given name
func (v *PythonCodeValidator) HasClass(filename, className string) error {
	pattern := fmt.Sprintf(`class %s`, className)
	return v.Contains(filename, pattern)
}

// HasMethod checks if the file contains a method with the given name
func (v *PythonCodeValidator) HasMethod(filename, methodName string) error {
	pattern := fmt.Sprintf(`def %s`, methodName)
	return v.Contains(filename, pattern)
}

// HasConstant checks if the file contains a constant with the given name
func (v *PythonCodeValidator) HasConstant(filename, constantName string) error {
	content := v.renderMap.Get(filename)
	if content == "" {
		return fmt.Errorf("file %s does not exist in render map", filename)
	}

	// Check for constant patterns (ClassVar, assignment, etc.)
	patterns := []string{
		fmt.Sprintf("%s =", constantName),
		fmt.Sprintf("%s: ", constantName),
	}

	found := false
	for _, pattern := range patterns {
		if strings.Contains(content, pattern) {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("file %s does not contain constant: %s", filename, constantName)
	}

	return nil
}
