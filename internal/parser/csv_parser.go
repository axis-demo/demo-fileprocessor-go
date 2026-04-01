package parser

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
)

// CSVOptions configures the CSV parser.
type CSVOptions struct {
	Delimiter  rune
	HasHeader  bool
	InferTypes bool
	Comment    rune
	MaxFields  int
}

// csvParser implements processor.Parser for CSV files.
type csvParser struct {
	opts CSVOptions
}

// NewCSVParser creates a new CSV parser with the given options.
func NewCSVParser(opts CSVOptions) processor.Parser {
	if opts.Delimiter == 0 {
		opts.Delimiter = ','
	}
	return &csvParser{opts: opts}
}

// Parse reads the CSV file at path and returns records and headers.
func (p *csvParser) Parse(path string) ([]processor.Record, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = p.opts.Delimiter
	r.TrimLeadingSpace = true
	r.LazyQuotes = true

	if p.opts.Comment != 0 {
		r.Comment = p.opts.Comment
	}
	if p.opts.MaxFields > 0 {
		r.FieldsPerRecord = p.opts.MaxFields
	} else {
		r.FieldsPerRecord = -1 // variable
	}

	var headers []string
	var records []processor.Record
	rowIndex := 0

	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("CSV read error at row %d: %w", rowIndex+1, err)
		}

		if rowIndex == 0 && p.opts.HasHeader {
			headers = make([]string, len(row))
			for i, h := range row {
				headers[i] = strings.TrimSpace(h)
			}
			rowIndex++
			continue
		}

		// If no header, generate column names col_0, col_1, ...
		if len(headers) == 0 {
			for i := range row {
				headers = append(headers, fmt.Sprintf("col_%d", i))
			}
		}

		rec := make(processor.Record, len(headers))
		for i, val := range row {
			if i >= len(headers) {
				break
			}
			key := headers[i]
			if p.opts.InferTypes {
				rec[key] = inferType(strings.TrimSpace(val))
			} else {
				rec[key] = strings.TrimSpace(val)
			}
		}
		records = append(records, rec)
		rowIndex++
	}

	return records, headers, nil
}

// inferType attempts to convert a string to a more specific Go type.
func inferType(s string) interface{} {
	if s == "" || strings.EqualFold(s, "null") || strings.EqualFold(s, "nil") {
		return nil
	}

	// Boolean
	switch strings.ToLower(s) {
	case "true", "yes", "1":
		return true
	case "false", "no", "0":
		return false
	}

	// Integer
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}

	// Float
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}

	// Default: string
	return s
}
