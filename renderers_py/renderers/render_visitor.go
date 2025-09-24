package renderers

import (
	"log"
	"os"

	node_types "github.com/daog1/cogoma/node_types"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"go.uber.org/zap"
)

// RenderVisitor renders Python code from IDL nodes
func RenderVisitor(path string, options *common.RenderOptions) func(interface{}) visitors.RenderMap {
	if options == nil {
		options = &common.RenderOptions{}
	}
	if options.DeleteFolderBeforeRendering == nil {
		deleteFolder := true
		options.DeleteFolderBeforeRendering = &deleteFolder
	}

	return func(root interface{}) visitors.RenderMap {
		// Delete existing generated folder
		if *options.DeleteFolderBeforeRendering {
			if err := os.RemoveAll(path); err != nil {
				log.Printf("Warning: Failed to remove existing output directory %s: %v", path, err)
			} else {
				log.Printf("Removed existing output directory: %s", path)
			}
		}

		// Create visitor and render
		visitor := visitors.NewRenderVisitor(options, zap.NewNop())
		var renderMapInterface visitors.RenderMap
		if rootNode, ok := root.(*node_types.RootNode); ok {
			renderMapInterface = visitor.VisitRoot(rootNode)
		} else {
			// Handle unsupported root types
			renderMapInterface = visitors.NewFileRenderMap()
		}

		// Convert interface to concrete type
		renderMap := visitors.NewFileRenderMap()
		if renderMapInterface != nil {
			if concreteMap, ok := renderMapInterface.(*visitors.FileRenderMap); ok {
				// Copy all files from the interface
				for _, key := range concreteMap.Keys() {
					renderMap.Add(key, concreteMap.Get(key))
				}
			}
		}

		// Write the render map to files
		if err := renderMap.Write(path); err != nil {
			log.Printf("Error: Failed to write files to %s: %v", path, err)
			// Return empty map on error instead of panicking
			return visitors.NewFileRenderMap()
		}

		log.Printf("Successfully rendered %d files to %s", renderMap.Size(), path)
		return renderMap
	}
}
