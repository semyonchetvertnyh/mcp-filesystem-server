package handler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/mcp"
)

func (fs *FilesystemHandler) HandleMoveFile(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	source, err := request.RequireString("source")
	if err != nil {
		return nil, err
	}
	destination, err := request.RequireString("destination")
	if err != nil {
		return nil, err
	}

	validDest, err := fs.movePath(source, destination)
	if err != nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				mcp.TextContent{
					Type: "text",
					Text: fmt.Sprintf("Error: %v", err),
				},
			},
			IsError: true,
		}, nil
	}

	resourceURI := pathToResourceURI(validDest)
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: fmt.Sprintf(
					"Successfully moved %s to %s",
					source,
					destination,
				),
			},
			mcp.EmbeddedResource{
				Type: "resource",
				Resource: mcp.TextResourceContents{
					URI:      resourceURI,
					MIMEType: "text/plain",
					Text:     fmt.Sprintf("Moved file: %s", validDest),
				},
			},
		},
	}, nil
}

// movePath resolves, validates and performs a single move/rename operation from
// source to destination. It creates the destination's parent directory if
// needed and returns the fully validated destination path on success.
//
// It is shared by HandleMoveFile (single move) and HandleMoveFiles (bulk move)
// so both tools behave identically for an individual operation.
func (fs *FilesystemHandler) movePath(source, destination string) (string, error) {
	// Handle empty or relative paths like "." or "./" by converting to the
	// current working directory.
	resolveCwd := func(p string) (string, error) {
		if p == "." || p == "./" {
			cwd, err := os.Getwd()
			if err != nil {
				return "", fmt.Errorf("resolving current directory: %w", err)
			}
			return cwd, nil
		}
		return p, nil
	}

	source, err := resolveCwd(source)
	if err != nil {
		return "", err
	}
	destination, err = resolveCwd(destination)
	if err != nil {
		return "", err
	}

	validSource, err := fs.validatePath(source)
	if err != nil {
		return "", fmt.Errorf("source path: %w", err)
	}

	// Check if source exists
	if _, err := os.Stat(validSource); os.IsNotExist(err) {
		return "", fmt.Errorf("source does not exist: %s", source)
	}

	// For destination path, validate the parent directory first and create it if needed
	destDir := filepath.Dir(destination)
	validDestDir, err := fs.validatePath(destDir)
	if err != nil {
		return "", fmt.Errorf("destination directory path: %w", err)
	}

	// Create parent directory for destination if it doesn't exist
	if err := os.MkdirAll(validDestDir, 0755); err != nil {
		return "", fmt.Errorf("creating destination directory: %w", err)
	}

	// Now validate the full destination path
	validDest, err := fs.validatePath(destination)
	if err != nil {
		return "", fmt.Errorf("destination path: %w", err)
	}

	if err := os.Rename(validSource, validDest); err != nil {
		return "", fmt.Errorf("moving file: %w", err)
	}

	return validDest, nil
}
