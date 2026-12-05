package quotes_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/quotes"
)

func TestPool_Draw(t *testing.T) {
	t.Parallel()

	custom := []quotes.Quote{
		{Text: "First", Author: "Alice"},
		{Text: "Second", Author: "Bob"},
		{Text: "Third", Author: "Carol"},
	}

	tests := []struct {
		name      string
		opts      []quotes.Option
		seed      int64
		wantMinSz int
	}{
		{
			name:      "default pool draws quote with zero seed",
			seed:      0,
			wantMinSz: 20,
		},
		{
			name:      "default pool draws deterministic quote with seed",
			seed:      42,
			wantMinSz: 20,
		},
		{
			name:      "custom pool draws deterministic quote with seed",
			opts:      []quotes.Option{quotes.WithQuotes(custom)},
			seed:      7,
			wantMinSz: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool := quotes.New(tt.opts...)

			q1, sz1, err := pool.Draw(tt.seed)
			require.NoError(t, err)
			require.NotNil(t, q1)
			assert.NotEmpty(t, q1.Text)
			assert.NotEmpty(t, q1.Author)
			assert.GreaterOrEqual(t, sz1, tt.wantMinSz)

			if tt.seed != 0 {
				q2, sz2, err := pool.Draw(tt.seed)
				require.NoError(t, err)
				assert.Equal(t, q1, q2)
				assert.Equal(t, sz1, sz2)
			}
		})
	}

	errTests := []struct {
		name    string
		opts    []quotes.Option
		wantErr error
	}{
		{
			name:    "empty pool returns ErrEmptyPool",
			opts:    []quotes.Option{quotes.WithQuotes(nil)},
			wantErr: quotes.ErrEmptyPool,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool := quotes.New(tt.opts...)
			_, _, err := pool.Draw(1)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
