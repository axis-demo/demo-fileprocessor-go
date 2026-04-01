package jsonutils

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// Pretty marshals v to indented JSON.
func Pretty(v interface{}) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ReadFile reads a JSON file and unmarshals it into v.
func ReadFile(path string, v interface{}) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("unmarshal %s: %w", path, err)
	}
	return nil
}

// WriteFile marshals v to JSON and writes it to path.
func WriteFile(path string, v interface{}, indent bool) error {
	var data []byte
	var err error
	if indent {
		data, err = json.MarshalIndent(v, "", "  ")
	} else {
		data, err = json.Marshal(v)
	}
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

// FlattenKeys returns all dot-separated key paths in a nested JSON object.
// e.g. {"a":{"b":1}} -> ["a.b"]
func FlattenKeys(obj map[string]interface{}) []string {
	var keys []string
	flattenKeysHelper("", obj, &keys)
	sort.Strings(keys)
	return keys
}

func flattenKeysHelper(prefix string, obj map[string]interface{}, keys *[]string) {
	for k, v := range obj {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		if nested, ok := v.(map[string]interface{}); ok {
			flattenKeysHelper(full, nested, keys)
		} else {
			*keys = append(*keys, full)
		}
	}
}

// ExtractField extracts a top-level string field from a raw JSON message.
func ExtractField(data []byte, field string) (string, error) {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return "", err
	}
	v, ok := obj[field]
	if !ok {
		return "", fmt.Errorf("field %q not found", field)
	}
	return fmt.Sprintf("%v", v), nil
}

// CountArrayElements returns the number of elements in a top-level JSON array file.
func CountArrayElements(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(data, &arr); err != nil {
		return 0, fmt.Errorf("unmarshal array in %s: %w", path, err)
	}
	return len(arr), nil
}

// MergeObjects merges multiple JSON objects into one. Later values overwrite earlier ones for the same key.
func MergeObjects(objects ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, obj := range objects {
		for k, v := range obj {
			result[k] = v
		}
	}
	return result
}
