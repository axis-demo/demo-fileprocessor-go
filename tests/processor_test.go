package tests

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/axis-demo/demo-fileprocessor-go/internal/config"
	"github.com/axis-demo/demo-fileprocessor-go/internal/parser"
	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
	"github.com/axis-demo/demo-fileprocessor-go/internal/reporter"
)

// --- helpers ---

func writeTempCSV(t *testing.T, rows [][]string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "test-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	w := csv.NewWriter(f)
	if err := w.WriteAll(rows); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func writeTempJSON(t *testing.T, data interface{}) string {
	t.Helper()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "test-*.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write(b); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

// --- CSV parser tests ---

func TestCSVParser_BasicParse(t *testing.T) {
	rows := [][]string{
		{"id", "name", "score"},
		{"1", "Alice", "95.5"},
		{"2", "Bob", "82.0"},
	}
	path := writeTempCSV(t, rows)

	p := parser.NewCSVParser(parser.CSVOptions{Delimiter: ',', HasHeader: true, InferTypes: true})
	records, headers, err := p.Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
	if len(headers) != 3 {
		t.Errorf("expected 3 headers, got %d", len(headers))
	}
}

func TestCSVParser_TypeInference(t *testing.T) {
	rows := [][]string{
		{"active", "count", "label"},
		{"true", "42", "hello"},
	}
	path := writeTempCSV(t, rows)
	p := parser.NewCSVParser(parser.CSVOptions{Delimiter: ',', HasHeader: true, InferTypes: true})
	records, _, err := p.Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if records[0]["active"] != true {
		t.Errorf("expected bool true, got %v (%T)", records[0]["active"], records[0]["active"])
	}
	if records[0]["count"] != int64(42) {
		t.Errorf("expected int64 42, got %v (%T)", records[0]["count"], records[0]["count"])
	}
}

// --- JSON parser tests ---

func TestJSONParser_ArrayRoot(t *testing.T) {
	data := []map[string]interface{}{
		{"id": 1, "name": "Alice"},
		{"id": 2, "name": "Bob"},
	}
	path := writeTempJSON(t, data)

	p := parser.NewJSONParser(parser.JSONOptions{ArrayRoot: true})
	records, headers, err := p.Parse(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
	if len(headers) != 2 {
		t.Errorf("expected 2 headers, got %d", len(headers))
	}
}

// --- Processor tests ---

func TestProcessor_FilterTransform(t *testing.T) {
	rows := [][]string{
		{"status", "amount"},
		{"completed", "100"},
		{"pending", "200"},
		{"completed", "300"},
	}
	path := writeTempCSV(t, rows)

	p := parser.NewCSVParser(parser.CSVOptions{Delimiter: ',', HasHeader: true})
	transforms := []processor.Transform{processor.FilterTransform("status", "completed")}
	proc := processor.New(config.Default(), p, transforms)

	result, err := proc.ProcessFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Rows) != 2 {
		t.Errorf("expected 2 rows after filter, got %d", len(result.Rows))
	}
}

func TestProcessor_LimitTransform(t *testing.T) {
	data := make([]map[string]interface{}, 10)
	for i := range data {
		data[i] = map[string]interface{}{"id": i}
	}
	path := writeTempJSON(t, data)

	p := parser.NewJSONParser(parser.JSONOptions{ArrayRoot: true})
	transforms := []processor.Transform{processor.LimitTransform(3)}
	proc := processor.New(config.Default(), p, transforms)

	result, err := proc.ProcessFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Rows) != 3 {
		t.Errorf("expected 3 rows after limit, got %d", len(result.Rows))
	}
}

func TestProcessor_WriteOutput_JSON(t *testing.T) {
	data := []map[string]interface{}{{"id": 1, "val": "x"}}
	path := writeTempJSON(t, data)

	p := parser.NewJSONParser(parser.JSONOptions{ArrayRoot: true})
	proc := processor.New(config.Default(), p, nil)
	result, _ := proc.ProcessFile(path)

	outPath := filepath.Join(t.TempDir(), "out.json")
	if err := proc.WriteOutput(result, outPath, "json"); err != nil {
		t.Fatalf("WriteOutput: %v", err)
	}
	if _, err := os.Stat(outPath); err != nil {
		t.Errorf("output file not created: %v", err)
	}
}

// --- Reporter tests ---

func TestReporter_TextFormat(t *testing.T) {
	result := &processor.Result{
		Rows:       []processor.Record{{"name": "Alice"}, {"name": "Bob"}},
		Headers:    []string{"name"},
		SourceFile: "test.json",
	}
	r := reporter.New(reporter.Options{Format: "text", Title: "Test Report", IncludeStats: true})
	out, err := r.Generate(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) == 0 {
		t.Error("expected non-empty report output")
	}
}

func TestReporter_JSONFormat(t *testing.T) {
	result := &processor.Result{
		Rows:       []processor.Record{{"x": 1}},
		Headers:    []string{"x"},
		SourceFile: "test.csv",
	}
	r := reporter.New(reporter.Options{Format: "json"})
	out, err := r.Generate(result)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(out), &parsed); err != nil {
		t.Errorf("output is not valid JSON: %v", err)
	}
}
