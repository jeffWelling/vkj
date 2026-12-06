package client_test

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationStatusesMatchV28Providers(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "csv", path: "/api/v1/migration/csv/status"},
		{name: "planka", path: "/api/v1/migration/planka/status"},
		{name: "ticktick", path: "/api/v1/migration/ticktick/status"},
		{name: "vikunja-file", path: "/api/v1/migration/vikunja-file/status"},
		{name: "wekan", path: "/api/v1/migration/wekan/status"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath string
			c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				fmt.Fprint(w, `{"status":"idle"}`)
			})
			defer srv.Close()

			var err error
			switch tc.name {
			case "csv":
				_, err = c.Migrations().CSVStatus()
			case "planka":
				_, err = c.Migrations().PlankaStatus()
			case "ticktick":
				_, err = c.Migrations().TickTickStatus()
			case "vikunja-file":
				_, err = c.Migrations().VikunjaFileStatus()
			case "wekan":
				_, err = c.Migrations().WekanStatus()
			}
			if err != nil {
				t.Fatalf("status: %v", err)
			}
			if gotPath != tc.path {
				t.Fatalf("path = %q, want %q", gotPath, tc.path)
			}
		})
	}
}

func TestMigrationPlankaMigrateUsesPost(t *testing.T) {
	var gotMethod, gotPath string
	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		fmt.Fprint(w, `{"message":"started"}`)
	})
	defer srv.Close()

	_, err := c.Migrations().PlankaMigrate(map[string]string{"url": "https://planka.example", "token": "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/migration/planka/migrate" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
}

func TestMigrationFileUploadUsesImportFieldAndPost(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "export.csv")
	if err := os.WriteFile(path, []byte("title\nhello\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var gotMethod, gotPath, gotFilename string
	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		file, header, err := r.FormFile("import")
		if err != nil {
			t.Errorf("FormFile(import): %v", err)
			return
		}
		defer file.Close()
		gotFilename = header.Filename
		_, _ = io.Copy(io.Discard, file)
		fmt.Fprint(w, `{"message":"started"}`)
	})
	defer srv.Close()

	_, err := c.Migrations().TickTickMigrate(path)
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/migration/ticktick/migrate" || gotFilename != "export.csv" {
		t.Fatalf("request = %s %s filename=%q", gotMethod, gotPath, gotFilename)
	}
}

func TestMigrationCSVPreviewSendsConfigField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "import.csv")
	if err := os.WriteFile(path, []byte("title\nhello\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var gotConfig string
	c, srv := testClient(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		gotConfig = r.FormValue("config")
		fmt.Fprint(w, `{"projects":[]}`)
	})
	defer srv.Close()

	_, err := c.Migrations().CSVPreview(path, `{"delimiter":","}`)
	if err != nil {
		t.Fatal(err)
	}
	if gotConfig != `{"delimiter":","}` {
		t.Fatalf("config = %q", gotConfig)
	}
}
