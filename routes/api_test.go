package routes_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPI(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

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
	}

	errTests := []struct {
		name     string
		body     string
		wantCode int
		wantText string
	}{
		{
			name:     "translates missing topic to Connect not_found",
			body:     `{"topic":"no-such-topic-xyz"}`,
			wantCode: http.StatusNotFound,
			wantText: `"code":"not_found"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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
}
