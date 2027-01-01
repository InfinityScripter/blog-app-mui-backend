package entities

import (
	"time"
)

// AuditEvent is one business action for the audit trail. Keep personal data out of Metadata.
type AuditEvent struct {
	// Action is a name in dot.case, for example post.created.
	Action string
	// ActorID and ActorRole replace the actor of the request, for example on sign-in.
	ActorID    *string
	ActorRole  *string
	TargetType string
	TargetID   string
	Metadata   map[string]any
}

// AuditLog is a stored event.
type AuditLog struct {
	ID         string         `db:"id"`
	Action     string         `db:"action"`
	ActorID    *string        `db:"actor_id"`
	ActorRole  *string        `db:"actor_role"`
	TargetType *string        `db:"target_type"`
	TargetID   *string        `db:"target_id"`
	Metadata   map[string]any `db:"metadata"`
	IP         *string        `db:"ip"`
	RequestID  *string        `db:"request_id"`
	CreatedAt  time.Time      `db:"created_at"`
}

// AuditFilter selects events for the admin page. Empty fields do not filter.
type AuditFilter struct {
	Action     string
	ActorID    string
	TargetType string
	Limit      int
	Offset     int
}
