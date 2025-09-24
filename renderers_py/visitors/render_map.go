package visitors

import (
	"os"
	"path/filepath"
)

// FileRenderMap holds the mapping of file paths to their content
type FileRenderMap struct {
	files map[string]string
}

// NewFileRenderMap creates a new FileRenderMap
func NewFileRenderMap() *FileRenderMap {
	return &FileRenderMap{
		files: make(map[string]string),
	}
}

// Add adds a file to the render map
func (rm *FileRenderMap) Add(path, content string) {
	rm.files[path] = content
}

// Has checks if a file exists in the render map
func (rm *FileRenderMap) Has(path string) bool {
	_, exists := rm.files[path]
	return exists
}

// Get gets the content of a file from the render map
func (rm *FileRenderMap) Get(path string) string {
	return rm.files[path]
}

// MergeWith merges this render map with others
func (rm *FileRenderMap) MergeWith(others ...*FileRenderMap) *FileRenderMap {
	for _, other := range others {
		for path, content := range other.files {
			rm.files[path] = content
		}
	}
	return rm
}

// Write writes all files to the specified directory
func (rm *FileRenderMap) Write(dir string) error {
	for path, content := range rm.files {
		fullPath := filepath.Join(dir, path)

		// Create directory if it doesn't exist
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return err
		}

		// Write file
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

// Keys returns all file paths in the render map
func (rm *FileRenderMap) Keys() []string {
	var keys []string
	for key := range rm.files {
		keys = append(keys, key)
	}
	return keys
}

// Size returns the number of files in the render map
func (rm *FileRenderMap) Size() int {
	return len(rm.files)
}
