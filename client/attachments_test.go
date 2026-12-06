package client_test

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAttachmentsList verifies that List sends GET to /api/v1/tasks/{taskID}/attachments.
func TestAttachmentsList(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `[{"id":1,"name":"report.pdf"},{"id":2,"name":"image.png"}]`)
	})
	defer srv.Close()

	raw, err := c.Attachments().List(42)
	if err != nil {
		t.Fatalf("List: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/attachments" {
		t.Errorf("path = %q, want /api/v1/tasks/42/attachments", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAttachmentsUpload verifies that Upload sends a multipart PUT request with
// the file content in the "files" form field.
func TestAttachmentsUpload(t *testing.T) {
	// Create a temporary file with known content.
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "hello.txt")
	if err := os.WriteFile(tmpFile, []byte("hello attachment"), 0600); err != nil {
		t.Fatalf("setup: write temp file: %v", err)
	}

	var gotMethod, gotPath string
	var gotFileContent string
	var gotFieldName string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path

		// Parse the multipart body.
		ct := r.Header.Get("Content-Type")
		mediaType, params, err := mime.ParseMediaType(ct)
		if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
			http.Error(w, "expected multipart content-type", http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
			gotFieldName = part.FormName()
			data, _ := io.ReadAll(part)
			gotFileContent = string(data)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"id":7,"name":"hello.txt"}`)
	})
	defer srv.Close()

	raw, err := c.Attachments().Upload(42, tmpFile)
	if err != nil {
		t.Fatalf("Upload: unexpected error: %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/attachments" {
		t.Errorf("path = %q, want /api/v1/tasks/42/attachments", gotPath)
	}
	if gotFieldName != "files" {
		t.Errorf("multipart field name = %q, want \"files\"", gotFieldName)
	}
	if gotFileContent != "hello attachment" {
		t.Errorf("file content = %q, want \"hello attachment\"", gotFileContent)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAttachmentsDelete verifies that Delete sends DELETE to the correct path.
func TestAttachmentsDelete(t *testing.T) {
	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"message":"attachment deleted"}`)
	})
	defer srv.Close()

	raw, err := c.Attachments().Delete(42, 7)
	if err != nil {
		t.Fatalf("Delete: unexpected error: %v", err)
	}
	if gotMethod != http.MethodDelete {
		t.Errorf("method = %q, want DELETE", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/attachments/7" {
		t.Errorf("path = %q, want /api/v1/tasks/42/attachments/7", gotPath)
	}
	if raw == nil {
		t.Fatal("raw response = nil, want non-nil")
	}
}

// TestAttachmentsDownload verifies that Download writes the response body to the
// specified output file.
func TestAttachmentsDownload(t *testing.T) {
	const fileContent = "binary attachment data"

	var gotMethod, gotPath string

	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, fileContent)
	})
	defer srv.Close()

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "downloaded.bin")

	if err := c.Attachments().Download(42, 7, outputPath); err != nil {
		t.Fatalf("Download: unexpected error: %v", err)
	}
	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if gotPath != "/api/v1/tasks/42/attachments/7" {
		t.Errorf("path = %q, want /api/v1/tasks/42/attachments/7", gotPath)
	}

	written, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if string(written) != fileContent {
		t.Errorf("file content = %q, want %q", written, fileContent)
	}
}
