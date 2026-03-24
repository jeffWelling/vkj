package output

import (
	"testing"
)

func TestSelectFieldsBasic(t *testing.T) {
	data := map[string]interface{}{
		"id":    1,
		"name":  "task one",
		"title": "my title",
		"done":  false,
	}
	result := SelectFields(data, []string{"id", "name"})
	if len(result) != 2 {
		t.Errorf("expected 2 fields, got %d", len(result))
	}
	if result["id"] != 1 {
		t.Errorf("id = %v, want 1", result["id"])
	}
	if result["name"] != "task one" {
		t.Errorf("name = %v, want 'task one'", result["name"])
	}
	if _, ok := result["done"]; ok {
		t.Error("'done' field should have been excluded")
	}
}

func TestSelectFieldsEmptyFieldList(t *testing.T) {
	data := map[string]interface{}{"id": 1, "name": "foo"}
	// empty fields slice → return all fields unchanged
	result := SelectFields(data, []string{})
	if len(result) != 2 {
		t.Errorf("expected all 2 fields returned, got %d", len(result))
	}
}

func TestSelectFieldsNilFieldList(t *testing.T) {
	data := map[string]interface{}{"id": 1, "name": "foo"}
	result := SelectFields(data, nil)
	if len(result) != 2 {
		t.Errorf("expected all 2 fields returned with nil slice, got %d", len(result))
	}
}

func TestSelectFieldsMissingKey(t *testing.T) {
	data := map[string]interface{}{"id": 1}
	// requesting a field that doesn't exist should not panic or add nil entry
	result := SelectFields(data, []string{"id", "nonexistent"})
	// nonexistent key not present in source — should not appear in result
	if _, ok := result["nonexistent"]; ok {
		t.Error("nonexistent field should not appear in result")
	}
	if result["id"] != 1 {
		t.Errorf("id = %v, want 1", result["id"])
	}
}

func TestSelectFieldsDoesNotMutateOriginal(t *testing.T) {
	data := map[string]interface{}{"id": 1, "name": "foo", "extra": "bar"}
	_ = SelectFields(data, []string{"id"})
	if len(data) != 3 {
		t.Error("SelectFields must not mutate the original map")
	}
}

func TestSelectFieldsFromSliceBasic(t *testing.T) {
	items := []interface{}{
		map[string]interface{}{"id": 1, "name": "a", "done": false},
		map[string]interface{}{"id": 2, "name": "b", "done": true},
	}
	result := SelectFieldsFromSlice(items, []string{"id", "name"})
	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}
	for i, item := range result {
		m, ok := item.(map[string]interface{})
		if !ok {
			t.Fatalf("item %d is not a map", i)
		}
		if _, ok := m["done"]; ok {
			t.Errorf("item %d should not have 'done' field", i)
		}
		if m["id"] == nil {
			t.Errorf("item %d missing 'id' field", i)
		}
	}
}

func TestSelectFieldsFromSliceNonMapItems(t *testing.T) {
	// Items that are not maps should be passed through unchanged
	items := []interface{}{"string-item", 42}
	result := SelectFieldsFromSlice(items, []string{"id"})
	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}
	if result[0] != "string-item" {
		t.Errorf("non-map item should pass through unchanged, got %v", result[0])
	}
}

func TestSelectFieldsFromSliceEmptyFields(t *testing.T) {
	items := []interface{}{
		map[string]interface{}{"id": 1, "name": "a"},
	}
	result := SelectFieldsFromSlice(items, nil)
	m, ok := result[0].(map[string]interface{})
	if !ok {
		t.Fatal("expected map")
	}
	if len(m) != 2 {
		t.Errorf("expected all fields with nil, got %d", len(m))
	}
}
