package feature_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	sampletests "laravel-go-grpc-sample/tests"
)

func TestInspireService_DrawQuote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		method    string
		body      map[string]any
		wantMinSz int32
	}{
		{
			name:      "post draws quote with default random selection",
			method:    http.MethodPost,
			body:      map[string]any{},
			wantMinSz: 20,
		},
		{
			name:      "post draws deterministic quote with seed",
			method:    http.MethodPost,
			body:      map[string]any{"seed": "42"},
			wantMinSz: 20,
		},
		{
			name:      "get works for idempotent no-side-effects rpc",
			method:    http.MethodGet,
			wantMinSz: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client := sampletests.New(t)
			const endpoint = "/inspire.InspireService/DrawQuote"

			if tt.method == http.MethodGet {
				getURL := endpoint + "?encoding=json&message=%7B%7D"
				res := client.GetJSON(getURL).AssertOK()
				payload := res.JSON[drawQuotePayload]()
				assert.NotEmpty(t, payload.Quote)
				assert.NotEmpty(t, payload.Author)
				assert.GreaterOrEqual(t, payload.PoolSize, tt.wantMinSz)
				return
			}

			res1 := client.PostJSON(endpoint, tt.body).AssertOK()
			p1 := res1.JSON[drawQuotePayload]()
			assert.NotEmpty(t, p1.Quote)
			assert.NotEmpty(t, p1.Author)
			assert.GreaterOrEqual(t, p1.PoolSize, tt.wantMinSz)

			if _, hasSeed := tt.body["seed"]; hasSeed {
				res2 := client.PostJSON(endpoint, tt.body).AssertOK()
				p2 := res2.JSON[drawQuotePayload]()
				assert.Equal(t, p1, p2)
			}
		})
	}
}

func TestProtoBuildCommand(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{
			name: "installs default go config and builds go stubs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !hasProtoToolchain() {
				t.Skip("buf/protoc toolchain not present in PATH")
			}

			client := sampletests.New(t)
			base := copyProtoWorkspace(t)

			client.Command("proto:install --force --base-path=" + base).
				AssertSuccessful()
			client.Command("proto:build --base-path=" + base).
				AssertSuccessful().
				AssertErrorOutputContains("Compiled Protobuf schemas")

			goStub := filepath.Join(
				base, "genproto", "go", "inspire", "inspireconnect",
				"inspire_service.connect.go",
			)
			assert.FileExists(t, goStub)
		})
	}
}
