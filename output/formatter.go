package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Formatter renders data to an io.Writer in a specific output format.
type Formatter interface {
	Format(w io.Writer, data interface{}, meta *Meta, fields []string) error
}

// JSONFormatter wraps data in a success envelope and writes indented JSON.
// If fields is non-nil, field selection is applied before encoding.
type JSONFormatter struct{}

func (f *JSONFormatter) Format(w io.Writer, data interface{}, meta *Meta, fields []string) error {
	if len(fields) > 0 {
		data = applyFieldSelection(data, fields)
	}
	return WriteSuccess(w, data, meta)
}

// QuietFormatter outputs only IDs: the single ID for a single resource,
// or one ID per line for a list.
type QuietFormatter struct{}

func (f *QuietFormatter) Format(w io.Writer, data interface{}, meta *Meta, fields []string) error {
	switch v := data.(type) {
	case []interface{}:
		for _, item := range v {
			id := extractID(item)
			fmt.Fprintln(w, id)
		}
	default:
		id := extractID(data)
		fmt.Fprintln(w, id)
	}
	return nil
}

// TableFormatter writes tab-separated columns with an uppercase header row.
// Set NoColor to true to suppress any future color escape sequences.
type TableFormatter struct {
	NoColor bool
}

func (f *TableFormatter) Format(w io.Writer, data interface{}, meta *Meta, fields []string) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	defer tw.Flush()

	switch v := data.(type) {
	case []interface{}:
		if len(v) == 0 {
			return nil
		}
		// Determine columns from fields or first item keys
		cols := resolveColumns(v[0], fields)
		writeTableHeader(tw, cols)
		for _, item := range v {
			writeTableRow(tw, item, cols)
		}
	default:
		// Single resource — treat as a one-row table
		cols := resolveColumns(data, fields)
		writeTableHeader(tw, cols)
		writeTableRow(tw, data, cols)
	}
	return nil
}

// TextFormatter writes key: value pairs, one per line.
type TextFormatter struct{}

func (f *TextFormatter) Format(w io.Writer, data interface{}, meta *Meta, fields []string) error {
	switch v := data.(type) {
	case []interface{}:
		for i, item := range v {
			if i > 0 {
				fmt.Fprintln(w)
			}
			writeKeyValues(w, item, fields)
		}
	default:
		writeKeyValues(w, data, fields)
	}
	return nil
}

// GetFormatter returns the appropriate Formatter for the given format string.
// quiet overrides format and returns a QuietFormatter.
// Unknown format strings fall back to JSONFormatter.
func GetFormatter(format string, quiet bool, noColor bool) Formatter {
	if quiet {
		return &QuietFormatter{}
	}
	switch strings.ToLower(format) {
	case "table":
		return &TableFormatter{NoColor: noColor}
	case "text":
		return &TextFormatter{}
	case "json", "":
		return &JSONFormatter{}
	default:
		return &JSONFormatter{}
	}
}

// ---- helpers ----

func applyFieldSelection(data interface{}, fields []string) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		return SelectFields(v, fields)
	case []interface{}:
		return SelectFieldsFromSlice(v, fields)
	default:
		return data
	}
}

func extractID(item interface{}) string {
	if m, ok := item.(map[string]interface{}); ok {
		if id, ok := m["id"]; ok {
			return fmt.Sprintf("%v", id)
		}
	}
	return fmt.Sprintf("%v", item)
}

// resolveColumns returns the ordered column list: fields if provided, else
// keys from the first item (map). Falls back to ["id"] if neither works.
func resolveColumns(item interface{}, fields []string) []string {
	if len(fields) > 0 {
		return fields
	}
	if m, ok := item.(map[string]interface{}); ok {
		cols := make([]string, 0, len(m))
		for k := range m {
			cols = append(cols, k)
		}
		return cols
	}
	return []string{"id"}
}

func writeTableHeader(w io.Writer, cols []string) {
	upper := make([]string, len(cols))
	for i, c := range cols {
		upper[i] = strings.ToUpper(c)
	}
	fmt.Fprintln(w, strings.Join(upper, "\t"))
}

func writeTableRow(w io.Writer, item interface{}, cols []string) {
	vals := make([]string, len(cols))
	if m, ok := item.(map[string]interface{}); ok {
		for i, col := range cols {
			vals[i] = fmt.Sprintf("%v", m[col])
		}
	} else {
		vals[0] = fmt.Sprintf("%v", item)
	}
	fmt.Fprintln(w, strings.Join(vals, "\t"))
}

func writeKeyValues(w io.Writer, item interface{}, fields []string) {
	if m, ok := item.(map[string]interface{}); ok {
		selected := SelectFields(m, fields)
		if len(selected) == 0 {
			selected = m
		}
		for k, v := range selected {
			fmt.Fprintf(w, "%s: %v\n", k, v)
		}
	} else {
		fmt.Fprintln(w, item)
	}
}
