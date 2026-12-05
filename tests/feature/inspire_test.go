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
		name       string
		method     string
		body       any
		wantAuthor string
		wantMinSz  int32
	}{
		{
			name:      "post draws quote from full pool",
			method:    http.MethodPost,
			body:      map[string]any{},
			wantMinSz: 20,
		},
		{
			name:       "post filters quote by topic",
			method:     http.MethodPost,
			body:       map[string]any{"topic": "simplicity"},
			wantAuthor: "Leonardo da Vinci",
			wantMinSz:  1,
		},
		{
			name:      "get works for idempotent no-side-effects rpc",
			method:    http.MethodGet,
			wantMinSz: 20,
		},
	}

	errTests := []struct {
		name     string
		body     map[string]any
		wantCode int
		wantErr  string
	}{
		{
			name:     "unknown topic returns connect not_found",
			body:     map[string]any{"topic": "unknown-topic-999"},
			wantCode: http.StatusNotFound,
			wantErr:  "not_found",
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

			res := client.PostJSON(endpoint, tt.body).AssertOK()
			payload := res.JSON[drawQuotePayload]()
			assert.NotEmpty(t, payload.Quote)
			assert.NotEmpty(t, payload.Author)
			assert.GreaterOrEqual(t, payload.PoolSize, tt.wantMinSz)
			if tt.wantAuthor != "" {
				assert.Equal(t, tt.wantAuthor, payload.Author)
			}
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			client := sampletests.New(t)
			const endpoint = "/inspire.InspireService/DrawQuote"

			client.PostJSON(endpoint, tt.body).
				AssertStatus(tt.wantCode).
				AssertJSONPath("code", tt.wantErr)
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
