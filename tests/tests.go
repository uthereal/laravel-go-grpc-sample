package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"laravel-go-grpc-sample/bootstrap"
)

// New boots an isolated Laravel test application client without a database.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	opts := append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), opts...)
}
