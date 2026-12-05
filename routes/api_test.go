package routes_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		body     string
		wantCode int
		wantText string
	}{
		{
			name:     "invokes DrawQuote over Connect JSON",
			body:     `{}`,
			wantCode: http.StatusOK,
			wantText: `"quote":`,
		},
		{
			name:     "invokes DrawQuote with deterministic seed",
			body:     `{"seed":"42"}`,
			wantCode: http.StatusOK,
			wantText: `"quote":`,
		},
	}

	errTests := []struct {
		name       string
		body       string
		authHeader string
		wantCode   int
		wantText   string
	}{
		{
			name:       "denies authenticated caller with permission_denied",
			body:       `{}`,
			authHeader: "Bearer demo-token",
			wantCode:   http.StatusForbidden,
			wantText:   `"code":"permission_denied"`,
		},
		{
			name:     "rejects out-of-range seed with invalid_argument",
			body:     `{"seed":"101"}`,
			wantCode: http.StatusBadRequest,
			wantText: `"code":"invalid_argument"`,
		},
		{
			name:     "rejects malformed JSON payload",
			body:     `{bad-json`,
			wantCode: http.StatusBadRequest,
			wantText: `"code":"invalid_argument"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := newRouteTestApp(t)
			req := httptest.NewRequest(
				http.MethodPost,
				"/inspire.InspireService/DrawQuote",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantText)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := newRouteTestApp(t)
			req := httptest.NewRequest(
				http.MethodPost,
				"/inspire.InspireService/DrawQuote",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantCode, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantText)
		})
	}
}
