// Package auth answers requests about registration, sign-in and sessions.
package auth

import (
	"fmt"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

const targetTypeUser = "user"

// userEvent is an audit event about a person who has no session yet, so the actor comes from the account.
func userEvent(action string, user entities.User, metadata map[string]any) entities.AuditEvent {
	return entities.AuditEvent{
		Action:     action,
		ActorID:    &user.ID,
		ActorRole:  new(string(user.Role)),
		TargetType: targetTypeUser,
		TargetID:   user.ID,
		Metadata:   metadata,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// codeText accepts a code that came as a string or as a number.
func codeText(code any) string {
	return strings.TrimSpace(fmt.Sprint(code))
}
