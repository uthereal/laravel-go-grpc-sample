package inspire_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"laravel-go-grpc-sample/rpc/inspire"
)

func TestErrors(t *testing.T) {
	ctxTimeout, cancel := context.WithTimeout(
		context.Background(), 5*time.Second,
	)
	defer cancel()
	require.NoError(t, ctxTimeout.Err())

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "nil request sentinel",
			err:  inspire.ErrNilRequest,
			want: "draw quote request cannot be nil",
		},
		{
			name: "empty pool sentinel",
			err:  inspire.ErrEmptyPool,
			want: "quote pool is empty",
		},
		{
			name: "quote not found sentinel",
			err:  inspire.ErrQuoteNotFound,
			want: "no quotes match requested topic",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, tt.err)
			assert.Equal(t, tt.want, tt.err.Error())
		})
	}
}
