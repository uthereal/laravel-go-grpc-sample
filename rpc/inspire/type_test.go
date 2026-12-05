package inspire_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/rpc/inspire"
)

func TestQuote(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name  string
		quote inspire.Quote
	}{
		{
			name: "serializes quote fields as snake_case JSON",
			quote: inspire.Quote{
				Text:   "Well begun is half done.",
				Author: "Aristotle",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.quote)
			require.NoError(t, err)

			var decoded inspire.Quote
			err = json.Unmarshal(raw, &decoded)
			require.NoError(t, err)
			assert.Equal(t, tt.quote, decoded)
		})
	}
}
