package client

import (
	"encoding/json"
	"fmt"
)

// MigrationsClient provides methods for Vikunja v2.8 migration endpoints.
type MigrationsClient struct {
	c *Client
}

// Migrations returns a MigrationsClient bound to this Client.
func (c *Client) Migrations() *MigrationsClient {
	return &MigrationsClient{c: c}
}

func (mc *MigrationsClient) status(provider string) (json.RawMessage, error) {
	return mc.c.Get(fmt.Sprintf("/api/v1/migration/%s/status", provider))
}

func (mc *MigrationsClient) fileMigrate(provider, filePath string) (json.RawMessage, error) {
	return mc.c.UploadMultipart(fmt.Sprintf("/api/v1/migration/%s/migrate", provider), "import", filePath, nil)
}

func (mc *MigrationsClient) CSVStatus() (json.RawMessage, error) {
	return mc.status("csv")
}

func (mc *MigrationsClient) CSVDetect(filePath string) (json.RawMessage, error) {
	return mc.c.UploadMultipart("/api/v1/migration/csv/detect", "import", filePath, nil)
}

func (mc *MigrationsClient) CSVPreview(filePath, config string) (json.RawMessage, error) {
	return mc.c.UploadMultipart("/api/v1/migration/csv/preview", "import", filePath, map[string]string{"config": config})
}

func (mc *MigrationsClient) CSVMigrate(filePath, config string) (json.RawMessage, error) {
	return mc.c.UploadMultipart("/api/v1/migration/csv/migrate", "import", filePath, map[string]string{"config": config})
}

func (mc *MigrationsClient) PlankaStatus() (json.RawMessage, error) {
	return mc.status("planka")
}

func (mc *MigrationsClient) PlankaMigrate(body interface{}) (json.RawMessage, error) {
	return mc.c.Post("/api/v1/migration/planka/migrate", body)
}

func (mc *MigrationsClient) TickTickStatus() (json.RawMessage, error) {
	return mc.status("ticktick")
}

func (mc *MigrationsClient) TickTickMigrate(filePath string) (json.RawMessage, error) {
	return mc.fileMigrate("ticktick", filePath)
}

func (mc *MigrationsClient) VikunjaFileStatus() (json.RawMessage, error) {
	return mc.status("vikunja-file")
}

func (mc *MigrationsClient) VikunjaFileMigrate(filePath string) (json.RawMessage, error) {
	return mc.fileMigrate("vikunja-file", filePath)
}

func (mc *MigrationsClient) WekanStatus() (json.RawMessage, error) {
	return mc.status("wekan")
}

func (mc *MigrationsClient) WekanMigrate(filePath string) (json.RawMessage, error) {
	return mc.fileMigrate("wekan", filePath)
}
