package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bytedance/sonic"
	node_types "github.com/daog1/cogoma/node_types"
	nodesfromanchor "github.com/daog1/cogoma/nodes_from_anchor"
	"github.com/daog1/cogoma/renderers_py/common"
	"github.com/daog1/cogoma/renderers_py/visitors"
	"github.com/urfave/cli/v3"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const version = "0.1.0"

func main() {
	cmd := &cli.Command{
		Name:    "renderers_py",
		Version: version,
		Usage:   "Render Codama IDL to Python code",
		Commands: []*cli.Command{
			{
				Name:    "render",
				Aliases: []string{"r"},
				Usage:   "Render Codama IDL to Python code",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Value:   "./generated",
						Usage:   "Output directory for generated code",
					},
					&cli.StringFlag{
						Name:    "dst",
						Aliases: []string{"d"},
						Value:   "generated",
						Usage:   "Destination folder",
					},
					&cli.StringFlag{
						Name:    "pkg",
						Aliases: []string{"p"},
						Usage:   "Set package name to generate, default value is metadata.name of the source IDL",
					},
					&cli.BoolFlag{
						Name:    "delete-folder",
						Aliases: []string{"f"},
						Value:   true,
						Usage:   "Delete output folder before rendering",
					},
					&cli.StringFlag{
						Name:    "log-level",
						Aliases: []string{"l"},
						Value:   "info",
						Usage:   "Log level: debug, info, warn, error",
					},
				},
				Action: renderAction,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		// Error is already printed by urfave/cli
		os.Exit(1)
	}
}

func renderAction(ctx context.Context, cmd *cli.Command) error {
	idlFile := cmd.Args().First()
	if idlFile == "" {
		return cli.Exit("missing IDL file argument", 1)
	}

	// Check if IDL file exists
	if _, err := os.Stat(idlFile); os.IsNotExist(err) {
		return cli.Exit(fmt.Sprintf("IDL file does not exist: %s", idlFile), 1)
	}

	// Parse log level
	var level zapcore.Level
	switch cmd.String("log-level") {
	case "debug":
		level = zap.DebugLevel
	case "info":
		level = zap.InfoLevel
	case "warn":
		level = zap.WarnLevel
	case "error":
		level = zap.ErrorLevel
	default:
		return cli.Exit(fmt.Sprintf("invalid log level: %s", cmd.String("log-level")), 1)
	}

	// Initialize logger
	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(level)
	logger, err := config.Build()
	if err != nil {
		return cli.Exit(fmt.Sprintf("failed to initialize logger: %v", err), 1)
	}
	defer logger.Sync()

	// Parse the IDL data into a root node
	rootNode, err := createRootNode(idlFile, logger)
	if err != nil {
		return cli.Exit(fmt.Sprintf("failed to parse IDL file: %v", err), 1)
	}

	// Print package name if provided
	if pkg := cmd.String("pkg"); pkg != "" {
		logger.Info("Package name set", zap.String("pkg", pkg))
	}

	// Set up render options
	deleteFolder := cmd.Bool("delete-folder")
	options := &common.RenderOptions{
		DeleteFolderBeforeRendering: &deleteFolder,
	}

	// Use dst parameter if provided, otherwise use output
	outputDir := cmd.String("output")
	if dst := cmd.String("dst"); dst != "generated" {
		outputDir = dst
	}

	// Get the absolute path for output
	absOutputPath, err := filepath.Abs(outputDir)
	if err != nil {
		return cli.Exit(fmt.Sprintf("failed to get absolute output path: %v", err), 1)
	}

	// Create visitor
	visitor := visitors.NewRenderVisitor(options, logger)

	// Visit root
	renderMap := visitor.VisitRoot(rootNode)

	// Create output dir
	err = os.MkdirAll(absOutputPath, 0755)
	if err != nil {
		logger.Error("Failed to create output dir", zap.Error(err))
		return err
	}

	// Write files
	if fm, ok := renderMap.(*visitors.FileRenderMap); ok {
		err = fm.Write(absOutputPath)
		if err != nil {
			logger.Error("Failed to write files", zap.Error(err))
			return err
		}
		logger.Info("Generated files", zap.Int("count", fm.Size()))
	} else {
		logger.Warn("RenderMap is not *FileRenderMap")
	}

	logger.Info("Generation complete")
	return nil
}

// createRootNode creates a root node from an IDL file
func createRootNode(idlFile string, logger *zap.Logger) (*node_types.RootNode, error) {
	// Read the IDL file
	idlData, err := os.ReadFile(idlFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read IDL file: %w", err)
	}

	// Check if Anchor
	var rawIdl map[string]interface{}
	if err := sonic.Unmarshal(idlData, &rawIdl); err != nil {
		logger.Error("Failed to unmarshal IDL", zap.Error(err))
		return nil, err
	}

	var rootNode *node_types.RootNode
	if metadata, ok := rawIdl["metadata"].(map[string]interface{}); ok {
		if spec, ok := metadata["spec"].(string); ok && spec == "0.1.0" {
			rootNode, err = nodesfromanchor.RootNodeFromAnchor(idlData)
			if err != nil {
				logger.Error("Failed to parse Anchor IDL", zap.Error(err))
				return nil, err
			}
		} else {
			rootNode, err = node_types.ParseIDLSpec(idlFile)
			if err != nil {
				logger.Error("Failed to parse Codama IDL", zap.Error(err))
				return nil, err
			}
		}
	} else {
		rootNode, err = node_types.ParseIDLSpec(idlFile)
		if err != nil {
			logger.Error("Failed to parse Codama IDL", zap.Error(err))
			return nil, err
		}
	}

	return rootNode, nil
}
