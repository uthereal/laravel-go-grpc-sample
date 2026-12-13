// Package models defines application domain models.
package models

import "strconv"

// User represents an authenticated application user.
type User struct {
	ID int64
}

// AuthIdentifier returns the user's unique identifier as a string.
func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword returns the user's password hash.
func (u User) AuthPassword() string {
	return ""
}

// AuthRememberToken returns the user's remember token.
func (u User) AuthRememberToken() string {
	return ""
}
