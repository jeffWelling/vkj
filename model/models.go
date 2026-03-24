// Package model defines pure data types for all Vikunja API resources.
// These structs match the JSON shapes returned by the Vikunja REST API and
// carry no methods or business logic.
package model

import "time"

// User represents a Vikunja user account.
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name,omitempty"`
	Email    string `json:"email,omitempty"`
}

// Label represents a task label / tag.
type Label struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	HexColor    string     `json:"hex_color,omitempty"`
	Created     time.Time  `json:"created"`
	Updated     time.Time  `json:"updated"`
	CreatedBy   *User      `json:"created_by,omitempty"`
}

// File represents a file stored in Vikunja (used by attachments).
type File struct {
	ID      int64     `json:"id"`
	Name    string    `json:"name"`
	Mime    string    `json:"mime,omitempty"`
	Size    int64     `json:"size"`
	Created time.Time `json:"created"`
}

// Attachment represents a file attached to a task.
type Attachment struct {
	ID     int64     `json:"id"`
	TaskID int64     `json:"task_id"`
	Created time.Time `json:"created"`
	File   *File     `json:"file,omitempty"`
}

// TaskReminder represents a reminder associated with a task.
type TaskReminder struct {
	Reminder   time.Time `json:"reminder"`
	RelativeTo string    `json:"relative_to,omitempty"`
}

// Task represents a Vikunja task with all of its fields.
type Task struct {
	ID                     int64         `json:"id"`
	Title                  string        `json:"title"`
	Description            string        `json:"description,omitempty"`
	Done                   bool          `json:"done"`
	DoneAt                 *time.Time    `json:"done_at,omitempty"`
	DueDate                *time.Time    `json:"due_date,omitempty"`
	StartDate              *time.Time    `json:"start_date,omitempty"`
	EndDate                *time.Time    `json:"end_date,omitempty"`
	Priority               int           `json:"priority"`
	ProjectID              int64         `json:"project_id"`
	RepeatAfter            int64         `json:"repeat_after,omitempty"`
	RepeatMode             int           `json:"repeat_mode,omitempty"`
	Reminders              []TaskReminder `json:"reminders,omitempty"`
	Assignees              []User        `json:"assignees,omitempty"`
	Labels                 []Label       `json:"labels,omitempty"`
	RelatedTasks           interface{}   `json:"related_tasks,omitempty"`
	Attachments            []Attachment  `json:"attachments,omitempty"`
	HexColor               string        `json:"hex_color,omitempty"`
	PercentDone            float64       `json:"percent_done,omitempty"`
	Identifier             string        `json:"identifier,omitempty"`
	Index                  int64         `json:"index,omitempty"`
	IsFavorite             bool          `json:"is_favorite,omitempty"`
	Position               float64       `json:"position,omitempty"`
	KanbanPosition         float64       `json:"kanban_position,omitempty"`
	BucketID               int64         `json:"bucket_id,omitempty"`
	CoverImageAttachmentID int64         `json:"cover_image_attachment_id,omitempty"`
	Created                time.Time     `json:"created"`
	Updated                time.Time     `json:"updated"`
	CreatedBy              *User         `json:"created_by,omitempty"`
}

// TaskRelation represents a directional relationship between two tasks.
type TaskRelation struct {
	TaskID       int64  `json:"task_id"`
	OtherTaskID  int64  `json:"other_task_id"`
	RelationKind string `json:"relation_kind"`
}

// Project represents a Vikunja project (formerly list).
type Project struct {
	ID              int64      `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description,omitempty"`
	Identifier      string     `json:"identifier,omitempty"`
	HexColor        string     `json:"hex_color,omitempty"`
	ParentProjectID int64      `json:"parent_project_id,omitempty"`
	Position        float64    `json:"position,omitempty"`
	IsArchived      bool       `json:"is_archived,omitempty"`
	IsFavorite      bool       `json:"is_favorite,omitempty"`
	Created         time.Time  `json:"created"`
	Updated         time.Time  `json:"updated"`
	Owner           *User      `json:"owner,omitempty"`
}

// Team represents a Vikunja team.
type Team struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Created     time.Time `json:"created"`
	Updated     time.Time `json:"updated"`
	CreatedBy   *User     `json:"created_by,omitempty"`
	Members     []User    `json:"members,omitempty"`
}

// Comment represents a comment on a task.
type Comment struct {
	ID      int64     `json:"id"`
	Comment string    `json:"comment"`
	Author  *User     `json:"author,omitempty"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
}

// Bucket represents a kanban bucket within a project view.
type Bucket struct {
	ID       int64   `json:"id"`
	Title    string  `json:"title"`
	Limit    int64   `json:"limit,omitempty"`
	Position float64 `json:"position,omitempty"`
	Count    int64   `json:"count,omitempty"`
}

// View represents a project view (list, kanban, gantt, etc.).
type View struct {
	ID                  int64       `json:"id"`
	Title               string      `json:"title"`
	ProjectID           int64       `json:"project_id"`
	ViewKind            string      `json:"view_kind"`
	Filter              interface{} `json:"filter,omitempty"`
	Position            float64     `json:"position,omitempty"`
	BucketConfiguration interface{} `json:"bucket_configuration,omitempty"`
}

// Webhook represents a Vikunja webhook for a project.
type Webhook struct {
	ID        int64     `json:"id"`
	TargetURL string    `json:"target_url"`
	Events    []string  `json:"events,omitempty"`
	ProjectID int64     `json:"project_id"`
	Secret    string    `json:"secret,omitempty"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
}

// Filter represents a saved task filter.
type Filter struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description,omitempty"`
	Filters     interface{} `json:"filters,omitempty"`
	IsFavorite  bool        `json:"is_favorite,omitempty"`
}

// Notification represents a user notification.
type Notification struct {
	ID           int64       `json:"id"`
	Name         string      `json:"name,omitempty"`
	Notification interface{} `json:"notification,omitempty"`
	Read         bool        `json:"read"`
	ReadAt       *time.Time  `json:"read_at,omitempty"`
	Created      time.Time   `json:"created"`
}

// ShareLink represents a project share link.
type ShareLink struct {
	ID           int64     `json:"id"`
	Hash         string    `json:"hash,omitempty"`
	Right        int       `json:"right,omitempty"`
	SharedByID   int64     `json:"shared_by_id,omitempty"`
	SharingType  int       `json:"sharing_type,omitempty"`
	Password     string    `json:"password,omitempty"`
	Created      time.Time `json:"created"`
	Updated      time.Time `json:"updated"`
}

// Subscription represents a user's subscription to a Vikunja entity (project, task, etc.).
type Subscription struct {
	ID       int64     `json:"id"`
	Entity   string    `json:"entity"`
	EntityID int64     `json:"entity_id"`
	Created  time.Time `json:"created"`
}

// Reaction represents an emoji reaction attached to a resource.
type Reaction struct {
	Value     string `json:"value"`
	CreatedBy *User  `json:"created_by,omitempty"`
}

// ServerInfo contains metadata about the Vikunja server instance.
type ServerInfo struct {
	Version             string `json:"version"`
	FrontendURL         string `json:"frontend_url,omitempty"`
	Motd                string `json:"motd,omitempty"`
	LinkSharingEnabled  bool   `json:"link_sharing_enabled"`
	MaxFileSize         int64  `json:"max_file_size,omitempty"`
	RegistrationEnabled bool   `json:"registration_enabled"`
}

// Token represents a Vikunja API token.
type Token struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Token     string     `json:"token,omitempty"`
	Created   time.Time  `json:"created"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}
