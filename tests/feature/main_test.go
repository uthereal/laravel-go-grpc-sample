package feature_test

import (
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

// hasProtoToolchain reports whether buf and Go protoc plugins are in PATH.
func hasProtoToolchain() bool {
	tools := []string{"buf", "protoc-gen-go", "protoc-gen-connect-go"}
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
