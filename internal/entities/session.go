package entities

import (
	"time"
)

// Session is what a signed-in browser keeps in its cookies.
type Session struct {
	AccessToken  string
	RefreshToken string
	CSRFToken    string
}

// RefreshToken is a stored refresh token. All tokens that replaced each other belong to one family.
type RefreshToken struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	TokenHash string    `db:"token_hash"`
	FamilyID  string    `db:"family_id"`
	ExpiresAt time.Time `db:"expires_at"`
	UserAgent *string   `db:"user_agent"`
}
