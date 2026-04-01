package csvutils

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

// CountRows returns the number of data rows in a CSV file (excluding header).
func CountRows(path string, hasHeader bool) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	count := 0
	first := true
	for {
		_, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, fmt.Errorf("read error: %w", err)
		}
		if first && hasHeader {
			first = false
			continue
		}
		count++
		first = false
	}
	return count, nil
}

// ReadHeader returns the header row of a CSV file.
func ReadHeader(path string, delimiter rune) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = delimiter
	r.FieldsPerRecord = -1

	row, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	headers := make([]string, len(row))
	for i, h := range row {
		headers[i] = strings.TrimSpace(h)
	}
	return headers, nil
}

// Merge merges multiple CSV files (with identical headers) into a single output file.
func Merge(outputPath string, inputPaths []string, delimiter rune) error {
	out, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer out.Close()

	w := csv.NewWriter(out)
	w.Comma = delimiter
	headerWritten := false

	for _, path := range inputPaths {
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("open %s: %w", path, err)
		}

		r := csv.NewReader(f)
		r.Comma = delimiter
		r.FieldsPerRecord = -1

		rows, err := r.ReadAll()
		f.Close()
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if len(rows) == 0 {
			continue
		}

		start := 0
		if !headerWritten {
			if err := w.Write(rows[0]); err != nil {
				return err
			}
			headerWritten = true
			start = 1
		} else {
			start = 1 // skip header of subsequent files
		}

		for _, row := range rows[start:] {
			if err := w.Write(row); err != nil {
				return err
			}
		}
	}

	w.Flush()
	return w.Error()
}

// SampleRows returns the first n data rows from a CSV file (after the header).
func SampleRows(path string, n int, delimiter rune) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = delimiter
	r.FieldsPerRecord = -1

	// skip header
	if _, err := r.Read(); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	var rows [][]string
	for i := 0; i < n; i++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}
