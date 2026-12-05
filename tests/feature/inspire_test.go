package feature_test

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sampletests "laravel-go-grpc-sample/tests"
)

func TestInspireService_DrawQuote(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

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
			client := sampletests.New(t)
			const endpoint = "/inspire.InspireService/DrawQuote"

			client.PostJSON(endpoint, tt.body).
				AssertStatus(tt.wantCode).
				AssertJSONPath("code", tt.wantErr)
		})
	}
}

func TestWelcomeView(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name     string
		path     string
		wantView string
	}{
		{
			name:     "serves welcome view with alpine ui and vite script",
			path:     "/",
			wantView: "welcome",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := sampletests.New(t)
			assetURL := builtAppAssetURL(t)

			client.Get(tt.path).
				AssertOK().
				AssertViewIs(tt.wantView).
				AssertSeeHTML(`data-testid="inspire-app"`).
				AssertSeeHTML(`data-testid="quote-text"`).
				AssertSeeHTML(`data-testid="quote-author"`).
				AssertSeeHTML(`data-testid="draw-button"`).
				AssertSeeHTML(`data-testid="quote-error"`).
				AssertSeeHTML(assetURL)

			client.Get(assetURL).AssertOK()
		})
	}
}

func TestProtoBuildCommand(t *testing.T) {
	tests := []struct {
		name      string
		includeTS bool
	}{
		{
			name:      "installs default go config and builds go stubs only",
			includeTS: false,
		},
		{
			name:      "installs with --protoc-gen-es and builds go and ts stubs",
			includeTS: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !hasProtoToolchain(tt.includeTS) {
				t.Skip("buf/protoc toolchain not present in PATH")
			}

			client := sampletests.New(t)
			base := copyProtoWorkspace(t)
			installCmd := "proto:install --force --base-path=" + base
			if tt.includeTS {
				installCmd += " --protoc-gen-es"
			}
			client.Command(installCmd).AssertSuccessful()

			client.Command("proto:build --deps=false --base-path=" + base).
				AssertSuccessful().
				AssertErrorOutputContains("Compiled Protobuf schemas")

			goStub := filepath.Join(
				base, "genproto", "go", "inspire", "inspireconnect",
				"inspire_service.connect.go",
			)
			assert.FileExists(t, goStub)

			tsStub := filepath.Join(
				base, "genproto", "ts", "inspire", "inspire_service_pb.ts",
			)
			if tt.includeTS {
				assert.FileExists(t, tsStub)
			} else {
				assert.NoFileExists(t, tsStub)
			}
		})
	}
}
