package client

import (
	"encoding/json"
)

// MigrationsClient provides methods for interacting with Vikunja migration endpoints.
type MigrationsClient struct {
	c *Client
}

// Migrations returns a MigrationsClient bound to this Client.
func (c *Client) Migrations() *MigrationsClient {
	return &MigrationsClient{c: c}
}

// TodoistStatus returns the migration status for Todoist.
// Corresponds to GET /api/v1/migration/todoist/status.
func (mc *MigrationsClient) TodoistStatus() (json.RawMessage, error) {
	return mc.c.Get("/api/v1/migration/todoist/status")
}

// TodoistMigrate triggers a Todoist migration.
// Corresponds to POST /api/v1/migration/todoist/migrate.
func (mc *MigrationsClient) TodoistMigrate(body interface{}) (json.RawMessage, error) {
	return mc.c.Update("/api/v1/migration/todoist/migrate", body)
}

// TrelloStatus returns the migration status for Trello.
// Corresponds to GET /api/v1/migration/trello/status.
func (mc *MigrationsClient) TrelloStatus() (json.RawMessage, error) {
	return mc.c.Get("/api/v1/migration/trello/status")
}

// TrelloMigrate triggers a Trello migration.
// Corresponds to POST /api/v1/migration/trello/migrate.
func (mc *MigrationsClient) TrelloMigrate(body interface{}) (json.RawMessage, error) {
	return mc.c.Update("/api/v1/migration/trello/migrate", body)
}

// TickTickStatus returns the migration status for TickTick.
// Corresponds to GET /api/v1/migration/ticktick/status.
func (mc *MigrationsClient) TickTickStatus() (json.RawMessage, error) {
	return mc.c.Get("/api/v1/migration/ticktick/status")
}

// TickTickMigrate triggers a TickTick migration via file upload.
// Corresponds to PUT /api/v1/migration/ticktick/migrate (multipart file upload).
func (mc *MigrationsClient) TickTickMigrate(filePath string) (json.RawMessage, error) {
	return mc.c.UploadFile("/api/v1/migration/ticktick/migrate", filePath)
}

// VikunjaFileStatus returns the migration status for Vikunja file imports.
// Corresponds to GET /api/v1/migration/vikunja-file/status.
func (mc *MigrationsClient) VikunjaFileStatus() (json.RawMessage, error) {
	return mc.c.Get("/api/v1/migration/vikunja-file/status")
}

// VikunjaFileMigrate triggers a Vikunja file migration via file upload.
// Corresponds to PUT /api/v1/migration/vikunja-file/migrate (multipart file upload).
func (mc *MigrationsClient) VikunjaFileMigrate(filePath string) (json.RawMessage, error) {
	return mc.c.UploadFile("/api/v1/migration/vikunja-file/migrate", filePath)
}

// MicrosoftTodoStatus returns the migration status for Microsoft To Do.
// Corresponds to GET /api/v1/migration/microsoft-todo/status.
func (mc *MigrationsClient) MicrosoftTodoStatus() (json.RawMessage, error) {
	return mc.c.Get("/api/v1/migration/microsoft-todo/status")
}

// MicrosoftTodoMigrate triggers a Microsoft To Do migration.
// Corresponds to POST /api/v1/migration/microsoft-todo/migrate.
func (mc *MigrationsClient) MicrosoftTodoMigrate(body interface{}) (json.RawMessage, error) {
	return mc.c.Update("/api/v1/migration/microsoft-todo/migrate", body)
}
