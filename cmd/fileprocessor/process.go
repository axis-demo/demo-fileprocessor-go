package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/axis-demo/demo-fileprocessor-go/internal/config"
	"github.com/axis-demo/demo-fileprocessor-go/internal/logger"
	"github.com/axis-demo/demo-fileprocessor-go/internal/parser"
	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
)

func newProcessCmd() *cobra.Command {
	var (
		inputFile   string
		outputFile  string
		outputFmt   string
		filterExpr  string
		sortField   string
		sortOrder   string
		limit       int
		skipHeader  bool
		delimiter   string
		batchSize   int
	)

	cmd := &cobra.Command{
		Use:   "process",
		Short: "Process a CSV or JSON file with optional transformations",
		Long: `Read a CSV or JSON file, apply optional transformations (filter, sort, limit),
and write the result to an output file or stdout.

Examples:
  fileprocessor process -i data/employees.json -o out/result.json
  fileprocessor process -i data/transactions.csv -o out/filtered.csv --filter "status=completed"
  fileprocessor process -i data/employees.json --sort salary --sort-order desc --limit 100`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.Get()
			start := time.Now()

			if inputFile == "" {
				return fmt.Errorf("--input flag is required")
			}
			if _, err := os.Stat(inputFile); os.IsNotExist(err) {
				return fmt.Errorf("input file not found: %s", inputFile)
			}

			cfg, err := config.Load(cfgFile)
			if err != nil {
				log.Warn("Could not load config, using defaults", "error", err)
				cfg = config.Default()
			}

			if batchSize > 0 {
				cfg.Processor.BatchSize = batchSize
			}

			log.Info("Starting process", "input", inputFile, "output", outputFile, "format", outputFmt)

			// Determine parser from file extension
			ext := strings.ToLower(inputFile[strings.LastIndex(inputFile, ".")+1:])
			var p processor.Parser
			switch ext {
			case "csv":
				p = parser.NewCSVParser(parser.CSVOptions{
					Delimiter:    rune(delimiter[0]),
					HasHeader:    !skipHeader,
					InferTypes:   true,
				})
			case "json":
				p = parser.NewJSONParser(parser.JSONOptions{
					ArrayRoot: true,
				})
			default:
				return fmt.Errorf("unsupported file extension: %s (supported: csv, json)", ext)
			}

			// Build transformation pipeline
			var transforms []processor.Transform
			if filterExpr != "" {
				parts := strings.SplitN(filterExpr, "=", 2)
				if len(parts) == 2 {
					transforms = append(transforms, processor.FilterTransform(parts[0], parts[1]))
				}
			}
			if sortField != "" {
				descending := strings.ToLower(sortOrder) == "desc"
				transforms = append(transforms, processor.SortTransform(sortField, descending))
			}
			if limit > 0 {
				transforms = append(transforms, processor.LimitTransform(limit))
			}

			proc := processor.New(cfg, p, transforms)
			result, err := proc.ProcessFile(inputFile)
			if err != nil {
				return fmt.Errorf("processing failed: %w", err)
			}

			if outputFile != "" {
				if err := proc.WriteOutput(result, outputFile, outputFmt); err != nil {
					return fmt.Errorf("writing output failed: %w", err)
				}
				log.Info("Output written", "path", outputFile, "rows", len(result.Rows))
			} else {
				fmt.Printf("Processed %d rows in %s\n", len(result.Rows), time.Since(start))
			}

			fmt.Printf("Done. Rows: %d, Duration: %s\n", len(result.Rows), time.Since(start))
			return nil
		},
	}

	cmd.Flags().StringVarP(&inputFile, "input", "i", "", "input file path (required)")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "output file path (default: stdout)")
	cmd.Flags().StringVar(&outputFmt, "format", "json", "output format: json, csv, text")
	cmd.Flags().StringVar(&filterExpr, "filter", "", "filter expression: field=value")
	cmd.Flags().StringVar(&sortField, "sort", "", "field name to sort by")
	cmd.Flags().StringVar(&sortOrder, "sort-order", "asc", "sort order: asc, desc")
	cmd.Flags().IntVar(&limit, "limit", 0, "maximum number of rows to output (0 = unlimited)")
	cmd.Flags().BoolVar(&skipHeader, "no-header", false, "CSV has no header row")
	cmd.Flags().StringVar(&delimiter, "delimiter", ",", "CSV field delimiter")
	cmd.Flags().IntVar(&batchSize, "batch-size", 0, "override batch size from config")

	return cmd
}
