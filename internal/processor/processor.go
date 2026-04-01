package processor

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/axis-demo/demo-fileprocessor-go/internal/config"
	"github.com/axis-demo/demo-fileprocessor-go/internal/logger"
)

// Record represents a single data row as a map of field name to value.
type Record map[string]interface{}

// Result holds the output of a processing run.
type Result struct {
	Rows      []Record
	Headers   []string
	SourceFile string
	ProcessedAt time.Time
	Stats       ProcessStats
}

// ProcessStats contains summary statistics from the processing run.
type ProcessStats struct {
	TotalRead    int
	TotalWritten int
	TotalSkipped int
	Duration     time.Duration
}

// Parser is the interface that CSV and JSON parsers implement.
type Parser interface {
	Parse(path string) ([]Record, []string, error)
}

// Transform is a function that takes a slice of records and returns a (possibly filtered/sorted) slice.
type Transform func([]Record) []Record

// Processor is the core file processing pipeline.
type Processor struct {
	cfg        *config.Config
	parser     Parser
	transforms []Transform
	log        logger.Logger
}

// New creates a new Processor with the given config, parser, and transformation pipeline.
func New(cfg *config.Config, p Parser, transforms []Transform) *Processor {
	return &Processor{
		cfg:        cfg,
		parser:     p,
		transforms: transforms,
		log:        logger.Get(),
	}
}

// ProcessFile reads and transforms the given file, returning a Result.
func (pr *Processor) ProcessFile(path string) (*Result, error) {
	start := time.Now()
	pr.log.Debug("ProcessFile start", "path", path)

	records, headers, err := pr.parser.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	totalRead := len(records)
	pr.log.Debug("Parsed records", "count", totalRead, "headers", headers)

	// Apply transformation pipeline
	for _, t := range pr.transforms {
		records = t(records)
	}

	elapsed := time.Since(start)
	pr.log.Info("Processing complete", "read", totalRead, "written", len(records), "duration", elapsed)

	return &Result{
		Rows:        records,
		Headers:     headers,
		SourceFile:  path,
		ProcessedAt: time.Now(),
		Stats: ProcessStats{
			TotalRead:    totalRead,
			TotalWritten: len(records),
			TotalSkipped: totalRead - len(records),
			Duration:     elapsed,
		},
	}, nil
}

// WriteOutput writes the result to the given output file in the specified format.
func (pr *Processor) WriteOutput(result *Result, outputPath string, format string) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer f.Close()

	switch strings.ToLower(format) {
	case "json":
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		return enc.Encode(result.Rows)

	case "csv":
		w := csv.NewWriter(f)
		// Write header
		if len(result.Headers) > 0 {
			if err := w.Write(result.Headers); err != nil {
				return fmt.Errorf("failed to write CSV header: %w", err)
			}
		}
		// Write rows
		for _, row := range result.Rows {
			var fields []string
			for _, h := range result.Headers {
				v := row[h]
				fields = append(fields, fmt.Sprintf("%v", v))
			}
			if err := w.Write(fields); err != nil {
				return fmt.Errorf("failed to write CSV row: %w", err)
			}
		}
		w.Flush()
		return w.Error()

	case "text":
		for i, row := range result.Rows {
			fmt.Fprintf(f, "--- Row %d ---\n", i+1)
			for _, h := range result.Headers {
				fmt.Fprintf(f, "  %s: %v\n", h, row[h])
			}
		}
		return nil

	default:
		return fmt.Errorf("unknown output format: %s", format)
	}
}

// FilterTransform returns a Transform that keeps records where field equals value.
func FilterTransform(field, value string) Transform {
	return func(records []Record) []Record {
		var out []Record
		for _, r := range records {
			if v, ok := r[field]; ok {
				if fmt.Sprintf("%v", v) == value {
					out = append(out, r)
				}
			}
		}
		return out
	}
}

// LimitTransform returns a Transform that caps the number of records at n.
func LimitTransform(n int) Transform {
	return func(records []Record) []Record {
		if n >= len(records) {
			return records
		}
		return records[:n]
	}
}
