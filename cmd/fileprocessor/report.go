package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/axis-demo/demo-fileprocessor-go/internal/config"
	"github.com/axis-demo/demo-fileprocessor-go/internal/logger"
	"github.com/axis-demo/demo-fileprocessor-go/internal/parser"
	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
	"github.com/axis-demo/demo-fileprocessor-go/internal/reporter"
)

func newReportCmd() *cobra.Command {
	var (
		inputFile   string
		outputFile  string
		reportFmt   string
		groupBy     string
		aggregateBy string
		includeStats bool
		title       string
	)

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a summary report from a CSV or JSON file",
		Long: `Read a CSV or JSON file and generate a formatted summary report.
Supports grouping, aggregation, and multiple output formats.

Examples:
  fileprocessor report -i data/transactions.csv --format text
  fileprocessor report -i data/employees.json --format html -o report.html --group-by department
  fileprocessor report -i data/transactions.csv --format json --aggregate-by category`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.Get()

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

			log.Info("Generating report", "input", inputFile, "format", reportFmt)

			ext := strings.ToLower(inputFile[strings.LastIndex(inputFile, ".")+1:])
			var p processor.Parser
			switch ext {
			case "csv":
				p = parser.NewCSVParser(parser.CSVOptions{Delimiter: ',', HasHeader: true, InferTypes: true})
			case "json":
				p = parser.NewJSONParser(parser.JSONOptions{ArrayRoot: true})
			default:
				return fmt.Errorf("unsupported extension: %s", ext)
			}

			proc := processor.New(cfg, p, nil)
			result, err := proc.ProcessFile(inputFile)
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			opts := reporter.Options{
				Format:       reportFmt,
				Title:        title,
				GroupByField: groupBy,
				AggregateBy:  aggregateBy,
				IncludeStats: includeStats,
			}

			r := reporter.New(opts)
			report, err := r.Generate(result)
			if err != nil {
				return fmt.Errorf("report generation failed: %w", err)
			}

			if outputFile != "" {
				if err := os.WriteFile(outputFile, []byte(report), 0644); err != nil {
					return fmt.Errorf("failed to write report: %w", err)
				}
				log.Info("Report written", "path", outputFile, "format", reportFmt)
				fmt.Printf("Report saved to: %s\n", outputFile)
			} else {
				fmt.Println(report)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&inputFile, "input", "i", "", "input file path (required)")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "output report file (default: stdout)")
	cmd.Flags().StringVar(&reportFmt, "format", "text", "report format: text, html, json")
	cmd.Flags().StringVar(&groupBy, "group-by", "", "field name to group rows by")
	cmd.Flags().StringVar(&aggregateBy, "aggregate-by", "", "field name to aggregate (sum/avg numeric values)")
	cmd.Flags().BoolVar(&includeStats, "stats", true, "include row count, field statistics in report")
	cmd.Flags().StringVar(&title, "title", "File Processing Report", "report title")

	return cmd
}
