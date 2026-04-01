package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
)

// JSONOptions configures the JSON parser.
type JSONOptions struct {
	// ArrayRoot: if true, the top-level JSON value must be an array of objects.
	// If false, the top-level value is treated as a single object.
	ArrayRoot bool

	// SchemaPath: optional path to a JSON schema file for validation.
	SchemaPath string

	// MaxRecords: if > 0, only the first N records are returned.
	MaxRecords int
}

// jsonParser implements processor.Parser for JSON files.
type jsonParser struct {
	opts JSONOptions
}

// NewJSONParser creates a new JSON parser with the given options.
func NewJSONParser(opts JSONOptions) processor.Parser {
	return &jsonParser{opts: opts}
}

// Parse reads the JSON file at path and returns records and inferred headers.
func (p *jsonParser) Parse(path string) ([]processor.Record, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read JSON file: %w", err)
	}

	var rawRecords []processor.Record

	if p.opts.ArrayRoot {
		var arr []map[string]interface{}
		if err := json.Unmarshal(data, &arr); err != nil {
			return nil, nil, fmt.Errorf("JSON parse error (expected array): %w", err)
		}
		rawRecords = make([]processor.Record, len(arr))
		for i, item := range arr {
			rawRecords[i] = processor.Record(item)
		}
	} else {
		var obj map[string]interface{}
		if err := json.Unmarshal(data, &obj); err != nil {
			return nil, nil, fmt.Errorf("JSON parse error (expected object): %w", err)
		}
		rawRecords = []processor.Record{processor.Record(obj)}
	}

	// Apply MaxRecords limit
	if p.opts.MaxRecords > 0 && len(rawRecords) > p.opts.MaxRecords {
		rawRecords = rawRecords[:p.opts.MaxRecords]
	}

	// Infer headers from first record
	headers := inferHeaders(rawRecords)

	return rawRecords, headers, nil
}

// inferHeaders collects and sorts all unique top-level keys from the records,
// using the first record's key order as a base.
func inferHeaders(records []processor.Record) []string {
	if len(records) == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	var ordered []string

	// First, add keys from the first record in their natural order
	// (Go maps don't preserve order, so we sort for determinism)
	firstKeys := make([]string, 0, len(records[0]))
	for k := range records[0] {
		firstKeys = append(firstKeys, k)
	}
	sort.Strings(firstKeys)

	for _, k := range firstKeys {
		seen[k] = struct{}{}
		ordered = append(ordered, k)
	}

	// Then add any additional keys from subsequent records
	for _, rec := range records[1:] {
		for k := range rec {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				ordered = append(ordered, k)
			}
		}
	}

	return ordered
}

// ValidateSchema performs basic structural validation of records against a
// simple required-fields schema map. Returns a list of validation errors.
func ValidateSchema(records []processor.Record, required []string) []string {
	var errors []string
	reqSet := make(map[string]struct{}, len(required))
	for _, f := range required {
		reqSet[f] = struct{}{}
	}

	for i, rec := range records {
		for field := range reqSet {
			if _, ok := rec[field]; !ok {
				errors = append(errors, fmt.Sprintf("row %d: missing required field %q", i+1, field))
			}
		}
	}
	return errors
}
