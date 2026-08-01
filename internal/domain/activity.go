package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ActivityLog is an immutable audit trail entry.
// We store before/after changes as JSONB so any field change is captured
// without needing a separate table per entity type.
type ActivityLog struct {
	ID          uuid.UUID       `json:"id"`
	WorkspaceID uuid.UUID       `json:"workspace_id"`
	ActorID     uuid.UUID       `json:"actor_id"`
	EntityType  string          `json:"entity_type"` // "task", "project", "member"
	EntityID    uuid.UUID       `json:"entity_id"`
	Action      string          `json:"action"` // "created", "updated", "deleted", "assigned"
	Changes     json.RawMessage `json:"changes,omitempty"` // {"field": {"before": x, "after": y}}
	CreatedAt   time.Time       `json:"created_at"`
	Actor       *User           `json:"actor,omitempty"`
}

// Notification is a user-facing alert about something that happened.
type Notification struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	Type      string          `json:"type"` // "task_assigned", "comment_added", "mentioned"
	Payload   json.RawMessage `json:"payload"`
	IsRead    bool            `json:"is_read"`
	CreatedAt time.Time       `json:"created_at"`
}
