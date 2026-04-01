package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/axis-demo/demo-fileprocessor-go/internal/config"
	"github.com/axis-demo/demo-fileprocessor-go/internal/logger"
	"github.com/axis-demo/demo-fileprocessor-go/internal/parser"
	"github.com/axis-demo/demo-fileprocessor-go/internal/processor"
)

func newConvertCmd() *cobra.Command {
	var (
		inputFile  string
		outputFile string
		delimiter  string
		prettyJSON bool
		arrayRoot  bool
		noHeader   bool
	)

	cmd := &cobra.Command{
		Use:   "convert",
		Short: "Convert between CSV and JSON formats",
		Long: `Convert a CSV file to JSON or a JSON file to CSV.
The output format is inferred from the output file extension,
or can be specified explicitly.

Examples:
  fileprocessor convert -i data/transactions.csv -o data/transactions.json
  fileprocessor convert -i data/employees.json -o data/employees.csv --delimiter ","
  fileprocessor convert -i data/transactions.csv -o data/transactions.json --pretty`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.Get()

			if inputFile == "" {
				return fmt.Errorf("--input flag is required")
			}
			if outputFile == "" {
				return fmt.Errorf("--output flag is required")
			}
			if _, err := os.Stat(inputFile); os.IsNotExist(err) {
				return fmt.Errorf("input file not found: %s", inputFile)
			}

			cfg, err := config.Load(cfgFile)
			if err != nil {
				log.Warn("Could not load config, using defaults", "error", err)
				cfg = config.Default()
			}

			inExt := strings.ToLower(strings.TrimPrefix(filepath.Ext(inputFile), "."))
			outExt := strings.ToLower(strings.TrimPrefix(filepath.Ext(outputFile), "."))

			if inExt == outExt {
				return fmt.Errorf("input and output formats are the same: %s", inExt)
			}
			if inExt != "csv" && inExt != "json" {
				return fmt.Errorf("unsupported input format: %s (supported: csv, json)", inExt)
			}
			if outExt != "csv" && outExt != "json" {
				return fmt.Errorf("unsupported output format: %s (supported: csv, json)", outExt)
			}

			log.Info("Converting", "input", inputFile, "from", inExt, "to", outExt)

			delRune := ','
			if len(delimiter) > 0 {
				delRune = rune(delimiter[0])
			}

			var p processor.Parser
			switch inExt {
			case "csv":
				p = parser.NewCSVParser(parser.CSVOptions{
					Delimiter:  delRune,
					HasHeader:  !noHeader,
					InferTypes: true,
				})
			case "json":
				p = parser.NewJSONParser(parser.JSONOptions{
					ArrayRoot: arrayRoot,
				})
			}

			proc := processor.New(cfg, p, nil)
			result, err := proc.ProcessFile(inputFile)
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			if err := proc.WriteOutput(result, outputFile, outExt); err != nil {
				return fmt.Errorf("failed to write output: %w", err)
			}

			fi, _ := os.Stat(outputFile)
			size := int64(0)
			if fi != nil {
				size = fi.Size()
			}
			log.Info("Conversion complete", "output", outputFile, "rows", len(result.Rows), "bytes", size)
			fmt.Printf("Converted %d rows from %s to %s -> %s (%d bytes)\n",
				len(result.Rows), inExt, outExt, outputFile, size)
			return nil
		},
	}

	cmd.Flags().StringVarP(&inputFile, "input", "i", "", "input file path (required)")
	cmd.Flags().StringVarP(&outputFile, "output", "o", "", "output file path (required)")
	cmd.Flags().StringVar(&delimiter, "delimiter", ",", "CSV field delimiter (for CSV input/output)")
	cmd.Flags().BoolVar(&prettyJSON, "pretty", false, "pretty-print JSON output with indentation")
	cmd.Flags().BoolVar(&arrayRoot, "array-root", true, "expect JSON input to be a top-level array")
	cmd.Flags().BoolVar(&noHeader, "no-header", false, "CSV input has no header row")

	return cmd
}
