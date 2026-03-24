package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestWriteSuccessBasic(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{"id": 1, "name": "test"}
	err := WriteSuccess(&buf, data, nil)
	if err != nil {
		t.Fatalf("WriteSuccess returned error: %v", err)
	}

	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, buf.String())
	}
	if !env.Success {
		t.Error("expected success=true")
	}
	if env.Error != nil {
		t.Errorf("expected no error field, got %v", env.Error)
	}
}

func TestWriteSuccessContainsData(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{"id": 42, "title": "hello"}
	if err := WriteSuccess(&buf, data, nil); err != nil {
		t.Fatal(err)
	}

	raw := buf.String()
	if !strings.Contains(raw, `"success"`) {
		t.Error("output missing 'success' key")
	}
	if !strings.Contains(raw, `"data"`) {
		t.Error("output missing 'data' key")
	}
	if !strings.Contains(raw, "42") {
		t.Error("output missing data value 42")
	}
}

func TestWriteSuccessWithMeta(t *testing.T) {
	var buf bytes.Buffer
	meta := &Meta{Total: 100, Page: 2, PerPage: 20, TotalPages: 5}
	if err := WriteSuccess(&buf, []int{1, 2, 3}, meta); err != nil {
		t.Fatal(err)
	}

	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if env.Meta == nil {
		t.Fatal("expected meta to be present")
	}
	if env.Meta.Total != 100 {
		t.Errorf("meta.total = %d, want 100", env.Meta.Total)
	}
	if env.Meta.Page != 2 {
		t.Errorf("meta.page = %d, want 2", env.Meta.Page)
	}
}

func TestWriteSuccessIsIndented(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteSuccess(&buf, map[string]interface{}{"k": "v"}, nil); err != nil {
		t.Fatal(err)
	}
	// Indented JSON has newlines
	if !strings.Contains(buf.String(), "\n") {
		t.Error("expected indented JSON output (with newlines)")
	}
}

func TestWriteErrorBasic(t *testing.T) {
	var buf bytes.Buffer
	apiErr := &APIError{Code: "not_found", Message: "resource not found"}
	WriteError(&buf, apiErr)

	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, buf.String())
	}
	if env.Success {
		t.Error("expected success=false for error envelope")
	}
	if env.Error == nil {
		t.Fatal("expected error field to be present")
	}
	if env.Error.Code != "not_found" {
		t.Errorf("error.code = %q, want %q", env.Error.Code, "not_found")
	}
}

func TestWriteErrorNoDataField(t *testing.T) {
	var buf bytes.Buffer
	WriteError(&buf, &APIError{Code: "server_error", Message: "boom"})

	raw := buf.String()
	// data should be omitted (omitempty) on error envelope
	if strings.Contains(raw, `"data"`) {
		t.Error("error envelope should not contain 'data' field")
	}
}

func TestEnvelopeMetaActionField(t *testing.T) {
	var buf bytes.Buffer
	meta := &Meta{Action: "created"}
	if err := WriteSuccess(&buf, map[string]interface{}{"id": 1}, meta); err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Meta.Action != "created" {
		t.Errorf("meta.action = %q, want %q", env.Meta.Action, "created")
	}
}
