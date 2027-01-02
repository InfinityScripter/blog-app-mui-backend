// Package entities has the domain types that services and repositories share.
package entities

// Role is the role of a blog user.
type Role string

// Roles from the users table.
const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// Actor is who sends the request.
type Actor struct {
	ID   string
	Role Role
	// IsService is true for the news bot: it signs requests with a service token, not with a session.
	IsService bool
}

// IsAdmin reports whether the actor may use the admin API.
func (a *Actor) IsAdmin() bool {
	return a != nil && a.Role == RoleAdmin
}
