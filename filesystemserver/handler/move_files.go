package handler

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/mark3labs/mcp-go/mcp"
)

// maxMoveOperations caps how many move operations a single move_files call
// will process, mirroring the guardrail read_multiple_files uses.
const maxMoveOperations = 100

// moveFileOp is one source -> destination pair to move.
type moveFileOp struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

// moveFilesArgs supports two ways of describing a batch of moves:
//
//  1. Explicit pairs, one per item, for arbitrary renames/moves:
//     {"operations": [{"source": "a.txt", "destination": "b/a.txt"}, ...]}
//
//  2. A convenience form for the common "move all these into one folder"
//     case, keeping each item's base name:
//     {"sources": ["a.txt", "b.txt"], "destination_dir": "archive"}
type moveFilesArgs struct {
	Operations     []moveFileOp `json:"operations"`
	Sources        []string     `json:"sources"`
	DestinationDir string       `json:"destination_dir"`
}

func (fs *FilesystemHandler) HandleMoveFiles(
	ctx context.Context,
	request mcp.CallToolRequest,
) (*mcp.CallToolResult, error) {
	var args moveFilesArgs
	if err := request.BindArguments(&args); err != nil {
		return nil, err
	}

	usesOperations := len(args.Operations) > 0
	usesSources := len(args.Sources) > 0 || args.DestinationDir != ""

	var ops []moveFileOp
	switch {
	case usesOperations && usesSources:
		return errorResult("Provide either 'operations' or 'sources' + 'destination_dir', not both"), nil

	case usesOperations:
		ops = args.Operations

	case usesSources:
		if args.DestinationDir == "" {
			return errorResult("'destination_dir' is required when 'sources' is provided"), nil
		}
		if len(args.Sources) == 0 {
			return errorResult("'sources' must not be empty"), nil
		}
		ops = make([]moveFileOp, 0, len(args.Sources))
		for _, src := range args.Sources {
			ops = append(ops, moveFileOp{
				Source:      src,
				Destination: filepath.Join(args.DestinationDir, filepath.Base(src)),
			})
		}

	default:
		return errorResult("No move operations specified. Provide 'operations', or 'sources' + 'destination_dir'."), nil
	}

	if len(ops) == 0 {
		return errorResult("No move operations specified."), nil
	}
	if len(ops) > maxMoveOperations {
		return errorResult(fmt.Sprintf(
			"Too many move operations requested. Maximum is %d per request.",
			maxMoveOperations,
		)), nil
	}

	var results []mcp.Content
	succeeded := 0
	for _, op := range ops {
		if op.Source == "" || op.Destination == "" {
			results = append(results, mcp.TextContent{
				Type: "text",
				Text: "Error: each operation requires both 'source' and 'destination'",
			})
			continue
		}

		validDest, err := fs.movePath(op.Source, op.Destination)
		if err != nil {
			results = append(results, mcp.TextContent{
				Type: "text",
				Text: fmt.Sprintf("Error moving '%s' to '%s': %v", op.Source, op.Destination, err),
			})
			continue
		}

		succeeded++
		resourceURI := pathToResourceURI(validDest)
		results = append(results,
			mcp.TextContent{
				Type: "text",
				Text: fmt.Sprintf("Successfully moved %s to %s", op.Source, op.Destination),
			},
			mcp.EmbeddedResource{
				Type: "resource",
				Resource: mcp.TextResourceContents{
					URI:      resourceURI,
					MIMEType: "text/plain",
					Text:     fmt.Sprintf("Moved file: %s", validDest),
				},
			},
		)
	}

	summary := mcp.TextContent{
		Type: "text",
		Text: fmt.Sprintf("Moved %d of %d item(s) successfully.", succeeded, len(ops)),
	}
	results = append([]mcp.Content{summary}, results...)

	return &mcp.CallToolResult{
		// Partial failures are reported per-item above; only a fully failed
		// batch (or a request-level validation problem, returned earlier) is
		// flagged as an error result.
		IsError: succeeded == 0,
		Content: results,
	}, nil
}

// errorResult builds a single-line error CallToolResult, matching the style
// used by the other handlers in this package.
func errorResult(message string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: message,
			},
		},
		IsError: true,
	}
}
