// Package policies defines authorization abilities for the application.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"laravel-go-grpc-sample/models"
)

// DrawQuote permits drawing a quote only for unauthenticated callers.
func DrawQuote() auth.GuestAbility[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user != nil {
			return auth.Deny("only unauthenticated callers may draw quotes")
		}
		return nil
	}
}
