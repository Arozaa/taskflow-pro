package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskStatus models a state machine. Valid transitions are enforced in the
// service layer, not in the database — business rules belong in business code.
type TaskStatus string

const (
	TaskStatusBacklog    TaskStatus = "backlog"
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusInReview   TaskStatus = "in_review"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// ValidTransitions defines which status moves are allowed.
// This is the state machine definition.
var ValidTransitions = map[TaskStatus][]TaskStatus{
	TaskStatusBacklog:    {TaskStatusTodo, TaskStatusCancelled},
	TaskStatusTodo:       {TaskStatusInProgress, TaskStatusCancelled},
	TaskStatusInProgress: {TaskStatusInReview, TaskStatusTodo, TaskStatusCancelled},
	TaskStatusInReview:   {TaskStatusDone, TaskStatusInProgress, TaskStatusCancelled},
	TaskStatusDone:       {TaskStatusTodo},         // can reopen
	TaskStatusCancelled:  {TaskStatusBacklog},       // can reopen
}

// CanTransitionTo returns true if moving from current status to next is valid.
func (s TaskStatus) CanTransitionTo(next TaskStatus) bool {
	for _, allowed := range ValidTransitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

type TaskPriority string

const (
	TaskPriorityNone   TaskPriority = "none"
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

// Task is the core work item. It supports sub-tasks via ParentTaskID.
// Position is a float to enable drag-and-drop reordering without
// renumbering all sibling tasks (LexoRank lite pattern).
type Task struct {
	ID             uuid.UUID    `json:"id"`
	ProjectID      uuid.UUID    `json:"project_id"`
	Title          string       `json:"title"`
	Description    string       `json:"description,omitempty"`
	Status         TaskStatus   `json:"status"`
	Priority       TaskPriority `json:"priority"`
	AssigneeID     *uuid.UUID   `json:"assignee_id,omitempty"`
	ReporterID     uuid.UUID    `json:"reporter_id"`
	ParentTaskID   *uuid.UUID   `json:"parent_task_id,omitempty"`
	Position       float64      `json:"position"`
	DueDate        *time.Time   `json:"due_date,omitempty"`
	EstimatedHours float64      `json:"estimated_hours,omitempty"`
	ActualHours    float64      `json:"actual_hours,omitempty"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
	DeletedAt      *time.Time   `json:"deleted_at,omitempty"`

	// Populated via JOIN — not stored columns
	Assignee  *User   `json:"assignee,omitempty"`
	Reporter  *User   `json:"reporter,omitempty"`
	Labels    []Label `json:"labels,omitempty"`
	SubTasks  []Task  `json:"sub_tasks,omitempty"`
}

// Label is a coloured tag that can be applied to tasks.
type Label struct {
	ID          uuid.UUID `json:"id"`
	WorkspaceID uuid.UUID `json:"workspace_id"`
	Name        string    `json:"name"`
	Color       string    `json:"color"` // hex value e.g. "#FF5733"
	CreatedAt   time.Time `json:"created_at"`
}

// Comment is a threaded message on a task.
type Comment struct {
	ID        uuid.UUID  `json:"id"`
	TaskID    uuid.UUID  `json:"task_id"`
	AuthorID  uuid.UUID  `json:"author_id"`
	Body      string     `json:"body"`
	IsEdited  bool       `json:"is_edited"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	Author    *User      `json:"author,omitempty"`
}

// TimeLog records time spent on a task by a user.
type TimeLog struct {
	ID              uuid.UUID `json:"id"`
	TaskID          uuid.UUID `json:"task_id"`
	UserID          uuid.UUID `json:"user_id"`
	Description     string    `json:"description,omitempty"`
	LoggedAt        time.Time `json:"logged_at"`
	DurationMinutes int       `json:"duration_minutes"`
	CreatedAt       time.Time `json:"created_at"`
}

// Attachment is a file linked to a task, stored in MinIO/S3.
type Attachment struct {
	ID         uuid.UUID `json:"id"`
	TaskID     uuid.UUID `json:"task_id"`
	UploaderID uuid.UUID `json:"uploader_id"`
	Filename   string    `json:"filename"`
	StorageKey string    `json:"storage_key"`
	MimeType   string    `json:"mime_type"`
	SizeBytes  int64     `json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}
