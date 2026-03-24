package output

// SelectFields returns a new map containing only the specified fields from data.
// If fields is nil or empty, the original map is returned unchanged.
func SelectFields(data map[string]interface{}, fields []string) map[string]interface{} {
	if len(fields) == 0 {
		return data
	}
	result := make(map[string]interface{}, len(fields))
	for _, f := range fields {
		if v, ok := data[f]; ok {
			result[f] = v
		}
	}
	return result
}

// SelectFieldsFromSlice applies SelectFields to each item in data that is a
// map[string]interface{}. Non-map items are passed through unchanged.
// If fields is nil or empty, the original slice items are returned unchanged.
func SelectFieldsFromSlice(data []interface{}, fields []string) []interface{} {
	result := make([]interface{}, len(data))
	for i, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			result[i] = SelectFields(m, fields)
		} else {
			result[i] = item
		}
	}
	return result
}
