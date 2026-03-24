package client

import (
	"encoding/json"
	"fmt"
)

// AttachmentsClient provides methods for interacting with Vikunja task attachment endpoints.
type AttachmentsClient struct {
	c *Client
}

// Attachments returns an AttachmentsClient bound to this Client.
func (c *Client) Attachments() *AttachmentsClient {
	return &AttachmentsClient{c: c}
}

// List retrieves all attachments for a task.
// Corresponds to GET /api/v1/tasks/{taskID}/attachments.
func (ac *AttachmentsClient) List(taskID int64) (json.RawMessage, error) {
	return ac.c.Get(fmt.Sprintf("/api/v1/tasks/%d/attachments", taskID))
}

// Upload attaches a file to a task using multipart/form-data.
// Vikunja uses PUT for creation: PUT /api/v1/tasks/{taskID}/attachments.
func (ac *AttachmentsClient) Upload(taskID int64, filePath string) (json.RawMessage, error) {
	return ac.c.UploadFile(fmt.Sprintf("/api/v1/tasks/%d/attachments", taskID), filePath)
}

// Download retrieves a specific attachment and writes it to outputPath.
// Corresponds to GET /api/v1/tasks/{taskID}/attachments/{attachmentID}.
func (ac *AttachmentsClient) Download(taskID, attachmentID int64, outputPath string) error {
	return ac.c.DownloadFile(fmt.Sprintf("/api/v1/tasks/%d/attachments/%d", taskID, attachmentID), outputPath)
}

// Delete removes an attachment from a task.
// Corresponds to DELETE /api/v1/tasks/{taskID}/attachments/{attachmentID}.
func (ac *AttachmentsClient) Delete(taskID, attachmentID int64) (json.RawMessage, error) {
	return ac.c.Delete(fmt.Sprintf("/api/v1/tasks/%d/attachments/%d", taskID, attachmentID))
}
