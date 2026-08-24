package handler

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

func TestHandleMoveFiles(t *testing.T) {
	tmpDir := t.TempDir()

	allowedDirs := resolveAllowedDirs(t, tmpDir)
	fsHandler, err := NewFilesystemHandler(allowedDirs)
	require.NoError(t, err)

	ctx := context.Background()

	writeFile := func(name, content string) string {
		p := filepath.Join(tmpDir, name)
		require.NoError(t, os.WriteFile(p, []byte(content), 0644))
		return p
	}

	t.Run("explicit operations", func(t *testing.T) {
		a := writeFile("a.txt", "a")
		b := writeFile("b.txt", "b")

		req := mcp.CallToolRequest{
			Params: mcp.CallToolParams{
				Arguments: map[string]interface{}{
					"operations": []interface{}{
						map[string]interface{}{
							"source":      a,
							"destination": filepath.Join(tmpDir, "moved", "a.txt"),
						},
						map[string]interface{}{
							"source":      b,
							"destination": filepath.Join(tmpDir, "moved", "b.txt"),
						},
					},
				},
			},
		}

		res, err := fsHandler.HandleMoveFiles(ctx, req)
		require.NoError(t, err)
		require.False(t, res.IsError)

		_, err = os.Stat(filepath.Join(tmpDir, "moved", "a.txt"))
		require.NoError(t, err)
		_, err = os.Stat(filepath.Join(tmpDir, "moved", "b.txt"))
		require.NoError(t, err)
		_, err = os.Stat(a)
		require.True(t, os.IsNotExist(err))
	})

	t.Run("sources plus destination_dir", func(t *testing.T) {
		c := writeFile("c.txt", "c")
		d := writeFile("d.txt", "d")
		destDir := filepath.Join(tmpDir, "archive")

		req := mcp.CallToolRequest{
			Params: mcp.CallToolParams{
				Arguments: map[string]interface{}{
					"sources":         []interface{}{c, d},
					"destination_dir": destDir,
				},
			},
		}

		res, err := fsHandler.HandleMoveFiles(ctx, req)
		require.NoError(t, err)
		require.False(t, res.IsError)

		_, err = os.Stat(filepath.Join(destDir, "c.txt"))
		require.NoError(t, err)
		_, err = os.Stat(filepath.Join(destDir, "d.txt"))
		require.NoError(t, err)
	})

	t.Run("partial failure does not abort the batch", func(t *testing.T) {
		e := writeFile("e.txt", "e")
		missing := filepath.Join(tmpDir, "does-not-exist.txt")

		req := mcp.CallToolRequest{
			Params: mcp.CallToolParams{
				Arguments: map[string]interface{}{
					"operations": []interface{}{
						map[string]interface{}{
							"source":      e,
							"destination": filepath.Join(tmpDir, "kept", "e.txt"),
						},
						map[string]interface{}{
							"source":      missing,
							"destination": filepath.Join(tmpDir, "kept", "missing.txt"),
						},
					},
				},
			},
		}

		res, err := fsHandler.HandleMoveFiles(ctx, req)
		require.NoError(t, err)
		require.False(t, res.IsError) // one of two succeeded

		_, err = os.Stat(filepath.Join(tmpDir, "kept", "e.txt"))
		require.NoError(t, err)
	})

	t.Run("both operations and sources given is an error", func(t *testing.T) {
		req := mcp.CallToolRequest{
			Params: mcp.CallToolParams{
				Arguments: map[string]interface{}{
					"operations": []interface{}{
						map[string]interface{}{"source": "a", "destination": "b"},
					},
					"sources":         []interface{}{"a"},
					"destination_dir": tmpDir,
				},
			},
		}

		res, err := fsHandler.HandleMoveFiles(ctx, req)
		require.NoError(t, err)
		require.True(t, res.IsError)
	})

	t.Run("nothing specified is an error", func(t *testing.T) {
		req := mcp.CallToolRequest{
			Params: mcp.CallToolParams{
				Arguments: map[string]interface{}{},
			},
		}

		res, err := fsHandler.HandleMoveFiles(ctx, req)
		require.NoError(t, err)
		require.True(t, res.IsError)
	})
}
