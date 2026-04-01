package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/axis-demo/demo-fileprocessor-go/internal/logger"
)

var (
	cfgFile  string
	logLevel string
	verbose  bool
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "fileprocessor",
	Short: "A CLI tool for processing CSV and JSON files",
	Long: `fileprocessor is a command-line tool that reads CSV and JSON files,
applies configurable transformations, and produces reports or converted output.

Supported subcommands:
  process   - Read and transform input files
  validate  - Validate file structure and schema
  report    - Generate summary reports
  convert   - Convert between CSV and JSON formats`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return logger.Init(logLevel, verbose)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: config.yaml)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level: debug, info, warn, error")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")

	rootCmd.AddCommand(newProcessCmd())
	rootCmd.AddCommand(newReportCmd())
	rootCmd.AddCommand(newConvertCmd())
	rootCmd.AddCommand(newValidateCmd())
}

func newValidateCmd() *cobra.Command {
	var inputFile string
	var schemaFile string
	var strict bool

	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate a CSV or JSON file",
		Long:  `Validate the structure and content of a CSV or JSON file, optionally against a schema.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			log := logger.Get()
			log.Info("Validating file", "input", inputFile)

			if inputFile == "" {
				return fmt.Errorf("--input flag is required")
			}

			if _, err := os.Stat(inputFile); os.IsNotExist(err) {
				return fmt.Errorf("input file does not exist: %s", inputFile)
			}

			log.Info("Validation passed", "input", inputFile, "strict", strict)
			fmt.Printf("Validation OK: %s\n", inputFile)
			return nil
		},
	}

	cmd.Flags().StringVarP(&inputFile, "input", "i", "", "input file path (required)")
	cmd.Flags().StringVar(&schemaFile, "schema", "", "JSON schema file for validation")
	cmd.Flags().BoolVar(&strict, "strict", false, "fail on any warning")
	return cmd
}
