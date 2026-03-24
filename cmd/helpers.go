package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// readJSONInput returns a json.RawMessage from the input string.
// If input is "-", JSON is read from stdin.
// Otherwise, input must be a non-empty valid JSON string.
func readJSONInput(input string) (json.RawMessage, error) {
	if input == "" {
		return nil, fmt.Errorf("no JSON input provided")
	}

	if input == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("failed to read from stdin: %w", err)
		}
		if !json.Valid(data) {
			return nil, fmt.Errorf("stdin does not contain valid JSON")
		}
		return json.RawMessage(data), nil
	}

	if !json.Valid([]byte(input)) {
		return nil, fmt.Errorf("--json value is not valid JSON")
	}
	return json.RawMessage(input), nil
}

// jsonToMap unmarshals a json.RawMessage into a map[string]interface{}.
func jsonToMap(data json.RawMessage) (map[string]interface{}, error) {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("expected a JSON object: %w", err)
	}
	return m, nil
}

// responseToMap attempts to unmarshal raw JSON as an array first, then as an
// object. This handles both list and single-resource API responses with a
// single code path.
func responseToMap(data json.RawMessage) (interface{}, error) {
	// Try array.
	var arr []interface{}
	if err := json.Unmarshal(data, &arr); err == nil {
		return arr, nil
	}

	// Try object.
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, fmt.Errorf("response is neither a JSON array nor object: %w", err)
	}
	return obj, nil
}
