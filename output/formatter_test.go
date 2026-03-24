package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// ---- JSONFormatter ----

func TestJSONFormatterSingleResource(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	data := map[string]interface{}{"id": 1, "name": "my task"}
	if err := f.Format(&buf, data, nil, nil); err != nil {
		t.Fatalf("Format returned error: %v", err)
	}

	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
	}
	if !env.Success {
		t.Error("expected success=true")
	}
}

func TestJSONFormatterWithFieldSelection(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	data := map[string]interface{}{"id": 7, "name": "foo", "done": false}
	if err := f.Format(&buf, data, nil, []string{"id", "name"}); err != nil {
		t.Fatal(err)
	}

	raw := buf.String()
	if strings.Contains(raw, `"done"`) {
		t.Error("expected 'done' field to be filtered out")
	}
	if !strings.Contains(raw, `"id"`) {
		t.Error("expected 'id' field to be present")
	}
}

func TestJSONFormatterSliceFieldSelection(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	data := []interface{}{
		map[string]interface{}{"id": 1, "name": "a", "extra": "x"},
		map[string]interface{}{"id": 2, "name": "b", "extra": "y"},
	}
	if err := f.Format(&buf, data, nil, []string{"id"}); err != nil {
		t.Fatal(err)
	}
	raw := buf.String()
	if strings.Contains(raw, `"extra"`) {
		t.Error("'extra' field should be filtered out")
	}
}

func TestJSONFormatterWithMeta(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	meta := &Meta{Total: 3, Page: 1, PerPage: 10, TotalPages: 1}
	if err := f.Format(&buf, []interface{}{}, meta, nil); err != nil {
		t.Fatal(err)
	}
	var env Envelope
	if err := json.Unmarshal(buf.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Meta == nil || env.Meta.Total != 3 {
		t.Errorf("expected meta.total=3, got %v", env.Meta)
	}
}

// ---- QuietFormatter ----

func TestQuietFormatterSingleResource(t *testing.T) {
	f := &QuietFormatter{}
	var buf bytes.Buffer
	data := map[string]interface{}{"id": float64(42), "name": "ignored"}
	if err := f.Format(&buf, data, nil, nil); err != nil {
		t.Fatal(err)
	}
	out := strings.TrimSpace(buf.String())
	if out != "42" {
		t.Errorf("quiet single resource: got %q, want %q", out, "42")
	}
}

func TestQuietFormatterSingleResourceStringID(t *testing.T) {
	f := &QuietFormatter{}
	var buf bytes.Buffer
	data := map[string]interface{}{"id": "abc-123", "name": "ignored"}
	if err := f.Format(&buf, data, nil, nil); err != nil {
		t.Fatal(err)
	}
	out := strings.TrimSpace(buf.String())
	if out != "abc-123" {
		t.Errorf("quiet string id: got %q, want %q", out, "abc-123")
	}
}

func TestQuietFormatterList(t *testing.T) {
	f := &QuietFormatter{}
	var buf bytes.Buffer
	data := []interface{}{
		map[string]interface{}{"id": float64(1), "name": "a"},
		map[string]interface{}{"id": float64(2), "name": "b"},
		map[string]interface{}{"id": float64(3), "name": "c"},
	}
	if err := f.Format(&buf, data, nil, nil); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %v", len(lines), lines)
	}
	expected := []string{"1", "2", "3"}
	for i, exp := range expected {
		if lines[i] != exp {
			t.Errorf("line %d: got %q, want %q", i, lines[i], exp)
		}
	}
}

func TestQuietFormatterEmptyList(t *testing.T) {
	f := &QuietFormatter{}
	var buf bytes.Buffer
	if err := f.Format(&buf, []interface{}{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	if buf.Len() != 0 {
		t.Errorf("expected empty output for empty list, got %q", buf.String())
	}
}

// ---- TableFormatter ----

func TestTableFormatterHeader(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer
	data := []interface{}{
		map[string]interface{}{"id": float64(1), "name": "task one", "done": false},
	}
	if err := f.Format(&buf, data, nil, []string{"id", "name", "done"}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("expected at least header + 1 row, got %d lines", len(lines))
	}
	header := strings.ToUpper(lines[0])
	if !strings.Contains(header, "ID") || !strings.Contains(header, "NAME") {
		t.Errorf("header missing expected columns, got: %q", lines[0])
	}
}

func TestTableFormatterRows(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer
	data := []interface{}{
		map[string]interface{}{"id": float64(1), "name": "alpha"},
		map[string]interface{}{"id": float64(2), "name": "beta"},
	}
	if err := f.Format(&buf, data, nil, []string{"id", "name"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "alpha") {
		t.Error("expected 'alpha' in table output")
	}
	if !strings.Contains(out, "beta") {
		t.Error("expected 'beta' in table output")
	}
}

func TestTableFormatterSingleResource(t *testing.T) {
	f := &TableFormatter{}
	var buf bytes.Buffer
	data := map[string]interface{}{"id": float64(5), "name": "single"}
	if err := f.Format(&buf, data, nil, []string{"id", "name"}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "single") {
		t.Error("expected 'single' in single-resource table output")
	}
}

// ---- GetFormatter factory ----

func TestGetFormatterJSON(t *testing.T) {
	f := GetFormatter("json", false, false)
	if _, ok := f.(*JSONFormatter); !ok {
		t.Errorf("expected *JSONFormatter, got %T", f)
	}
}

func TestGetFormatterQuietOverridesFormat(t *testing.T) {
	f := GetFormatter("json", true, false)
	if _, ok := f.(*QuietFormatter); !ok {
		t.Errorf("quiet=true should return *QuietFormatter, got %T", f)
	}
}

func TestGetFormatterTable(t *testing.T) {
	f := GetFormatter("table", false, false)
	if _, ok := f.(*TableFormatter); !ok {
		t.Errorf("expected *TableFormatter, got %T", f)
	}
}

func TestGetFormatterText(t *testing.T) {
	f := GetFormatter("text", false, false)
	if _, ok := f.(*TextFormatter); !ok {
		t.Errorf("expected *TextFormatter, got %T", f)
	}
}

func TestGetFormatterDefault(t *testing.T) {
	// unknown format falls back to JSON
	f := GetFormatter("", false, false)
	if _, ok := f.(*JSONFormatter); !ok {
		t.Errorf("empty format should return *JSONFormatter, got %T", f)
	}
}

func TestGetFormatterNoColor(t *testing.T) {
	f := GetFormatter("table", false, true)
	tf, ok := f.(*TableFormatter)
	if !ok {
		t.Fatalf("expected *TableFormatter, got %T", f)
	}
	if !tf.NoColor {
		t.Error("expected NoColor=true when noColor flag passed")
	}
}
