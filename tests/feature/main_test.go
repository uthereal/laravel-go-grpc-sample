package feature_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com/config"
)

// drawQuotePayload mirrors the Connect JSON response for DrawQuote.
type drawQuotePayload struct {
	Quote    string `json:"quote"`
	Author   string `json:"author"`
	PoolSize int32  `json:"poolSize"`
}

// manifestChunk mirrors one entry in Vite's .vite/manifest.json.
type manifestChunk struct {
	File string `json:"file"`
}

// hasProtoToolchain reports whether buf and protoc plugins are in PATH.
func hasProtoToolchain(withTS bool) bool {
	tools := []string{"buf", "protoc-gen-go", "protoc-gen-connect-go"}
	if withTS {
		tools = append(tools, "protoc-gen-es")
	}
	for _, tool := range tools {
		_, err := exec.LookPath(tool)
		if err != nil {
			return false
		}
	}
	return true
}

// copyProtoWorkspace copies go.mod and proto/ into a clean temp directory.
func copyProtoWorkspace(t *testing.T) string {
	t.Helper()

	root := config.Root()
	dst := t.TempDir()

	goMod := "module laravel-go-grpc-sample\n\ngo 1.27\n"
	err := os.WriteFile(filepath.Join(dst, "go.mod"), []byte(goMod), 0o600)
	require.NoError(t, err)

	srcProto := filepath.Join(root, "proto")
	dstProto := filepath.Join(dst, "proto")

	err = filepath.WalkDir(srcProto, func(
		path string, d os.DirEntry, walkErr error,
	) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(srcProto, path)
		if relErr != nil {
			return relErr
		}
		target := filepath.Join(dstProto, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		return os.WriteFile(target, data, 0o600)
	})
	require.NoError(t, err)
	return dst
}

// builtAppAssetURL resolves the built /build/... path from Vite's manifest.
func builtAppAssetURL(t *testing.T) string {
	t.Helper()

	manifestPath := filepath.Join(
		config.Root(), "public", "build", ".vite", "manifest.json",
	)
	raw, err := os.ReadFile(manifestPath)
	require.NoError(t, err)

	var manifest map[string]manifestChunk
	err = json.Unmarshal(raw, &manifest)
	require.NoError(t, err)

	entry, ok := manifest["resources/js/app.ts"]
	require.True(t, ok)
	return "/build/" + entry.File
}
