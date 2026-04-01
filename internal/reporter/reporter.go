package reporter

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
)

// Options configures the report generator.
type Options struct {
	Format       string // text, html, json
	Title        string
	GroupByField string
	AggregateBy  string
	IncludeStats bool
}

// Reporter generates formatted reports from processing results.
type Reporter struct {
	opts Options
}

// New creates a new Reporter with the given options.
func New(opts Options) *Reporter {
	if opts.Format == "" {
		opts.Format = "text"
	}
	if opts.Title == "" {
		opts.Title = "File Processing Report"
	}
	return &Reporter{opts: opts}
}

// Generate produces a formatted report string from the result.
func (r *Reporter) Generate(result *processor.Result) (string, error) {
	switch strings.ToLower(r.opts.Format) {
	case "text":
		return r.generateText(result), nil
	case "html":
		return r.generateHTML(result), nil
	case "json":
		return r.generateJSON(result)
	default:
		return "", fmt.Errorf("unsupported report format: %s", r.opts.Format)
	}
}

func (r *Reporter) generateText(result *processor.Result) string {
	var sb strings.Builder
	line := strings.Repeat("=", 60)

	sb.WriteString(line + "\n")
	sb.WriteString(fmt.Sprintf("  %s\n", r.opts.Title))
	sb.WriteString(fmt.Sprintf("  Generated: %s\n", time.Now().Format(time.RFC1123)))
	sb.WriteString(line + "\n\n")

	sb.WriteString(fmt.Sprintf("Source File : %s\n", result.SourceFile))
	sb.WriteString(fmt.Sprintf("Total Rows  : %d\n", len(result.Rows)))
	sb.WriteString(fmt.Sprintf("Headers     : %s\n\n", strings.Join(result.Headers, ", ")))

	if r.opts.IncludeStats {
		sb.WriteString("Processing Stats:\n")
		sb.WriteString(fmt.Sprintf("  Read    : %d\n", result.Stats.TotalRead))
		sb.WriteString(fmt.Sprintf("  Written : %d\n", result.Stats.TotalWritten))
		sb.WriteString(fmt.Sprintf("  Skipped : %d\n", result.Stats.TotalSkipped))
		sb.WriteString(fmt.Sprintf("  Duration: %s\n\n", result.Stats.Duration))
	}

	if r.opts.GroupByField != "" {
		groups := groupRecords(result.Rows, r.opts.GroupByField)
		sb.WriteString(fmt.Sprintf("Grouped by: %s\n", r.opts.GroupByField))
		sb.WriteString(strings.Repeat("-", 40) + "\n")

		keys := sortedKeys(groups)
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("  %-30s : %d rows\n", k, len(groups[k])))
		}
		sb.WriteString("\n")
	}

	if r.opts.AggregateBy != "" {
		stats := numericStats(result.Rows, r.opts.AggregateBy)
		sb.WriteString(fmt.Sprintf("Numeric stats for '%s':\n", r.opts.AggregateBy))
		sb.WriteString(fmt.Sprintf("  Min: %.2f\n  Max: %.2f\n  Sum: %.2f\n  Avg: %.2f\n\n",
			stats["min"], stats["max"], stats["sum"], stats["avg"]))
	}

	return sb.String()
}

func (r *Reporter) generateHTML(result *processor.Result) string {
	var sb strings.Builder
	sb.WriteString("<!DOCTYPE html><html><head><meta charset=\"UTF-8\">")
	sb.WriteString(fmt.Sprintf("<title>%s</title>", r.opts.Title))
	sb.WriteString("<style>body{font-family:sans-serif;margin:2em}table{border-collapse:collapse;width:100%%}")
	sb.WriteString("th,td{border:1px solid #ccc;padding:6px 10px;text-align:left}th{background:#f0f0f0}</style>")
	sb.WriteString("</head><body>")
	sb.WriteString(fmt.Sprintf("<h1>%s</h1>", r.opts.Title))
	sb.WriteString(fmt.Sprintf("<p>Source: %s &mdash; %d rows &mdash; %s</p>",
		result.SourceFile, len(result.Rows), time.Now().Format(time.RFC1123)))

	// Table of first 100 rows
	maxRows := 100
	if len(result.Rows) < maxRows {
		maxRows = len(result.Rows)
	}

	sb.WriteString("<h2>Data Preview</h2><table><thead><tr>")
	for _, h := range result.Headers {
		sb.WriteString(fmt.Sprintf("<th>%s</th>", h))
	}
	sb.WriteString("</tr></thead><tbody>")
	for _, row := range result.Rows[:maxRows] {
		sb.WriteString("<tr>")
		for _, h := range result.Headers {
			sb.WriteString(fmt.Sprintf("<td>%v</td>", row[h]))
		}
		sb.WriteString("</tr>")
	}
	sb.WriteString("</tbody></table>")
	sb.WriteString("</body></html>")
	return sb.String()
}

func (r *Reporter) generateJSON(result *processor.Result) (string, error) {
	type jsonReport struct {
		Title       string                 `json:"title"`
		GeneratedAt string                 `json:"generated_at"`
		SourceFile  string                 `json:"source_file"`
		RowCount    int                    `json:"row_count"`
		Headers     []string               `json:"headers"`
		Stats       processor.ProcessStats `json:"stats"`
	}
	rpt := jsonReport{
		Title:       r.opts.Title,
		GeneratedAt: time.Now().Format(time.RFC3339),
		SourceFile:  result.SourceFile,
		RowCount:    len(result.Rows),
		Headers:     result.Headers,
		Stats:       result.Stats,
	}
	b, err := json.MarshalIndent(rpt, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// groupRecords groups records by the value of the given field.
func groupRecords(records []processor.Record, field string) map[string][]processor.Record {
	groups := make(map[string][]processor.Record)
	for _, r := range records {
		key := fmt.Sprintf("%v", r[field])
		groups[key] = append(groups[key], r)
	}
	return groups
}

// numericStats returns min/max/sum/avg for the given field across all records.
func numericStats(records []processor.Record, field string) map[string]float64 {
	var values []float64
	sum := 0.0
	for _, r := range records {
		v := r[field]
		f, ok := toFloat64(v)
		if !ok {
			continue
		}
		values = append(values, f)
		sum += f
	}
	if len(values) == 0 {
		return map[string]float64{"min": 0, "max": 0, "sum": 0, "avg": 0}
	}
	min, max := values[0], values[0]
	for _, v := range values[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	avg := sum / float64(len(values))
	_ = math.Round(avg*100) / 100
	return map[string]float64{"min": min, "max": max, "sum": sum, "avg": avg}
}

func toFloat64(v interface{}) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case float32:
		return float64(t), true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	}
	return 0, false
}

func sortedKeys(m map[string][]processor.Record) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
