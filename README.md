# demo-fileprocessor-go

A Go CLI tool for processing, transforming, and generating reports from CSV and JSON files.

## Features

- **Process**: Read CSV/JSON input files, apply configurable transformations, write output
- **Validate**: Validate file structure, schema, and data integrity
- **Report**: Generate text, HTML, or JSON summary reports from processed data
- **Convert**: Convert between CSV and JSON formats with configurable options

## Installation

```bash
git clone https://github.com/axis-demo/demo-fileprocessor-go.git
cd demo-fileprocessor-go
go build -o bin/fileprocessor ./cmd/fileprocessor
```

## Usage

### Process a file

```bash
./bin/fileprocessor process --input data/transactions.csv --output out/result.json --format json
./bin/fileprocessor process --input data/employees.json --output out/filtered.json --filter "department=Engineering"
```

### Validate a file

```bash
./bin/fileprocessor validate --input data/transactions.csv
./bin/fileprocessor validate --input data/employees.json --schema schemas/employee.json
```

### Generate a report

```bash
./bin/fileprocessor report --input data/transactions.csv --format html --output reports/summary.html
./bin/fileprocessor report --input data/employees.json --format text
```

### Convert between formats

```bash
./bin/fileprocessor convert --input data/transactions.csv --output data/transactions.json
./bin/fileprocessor convert --input data/employees.json --output data/employees.csv --delimiter ","
```

## Configuration

The tool reads configuration from `config.yaml` or environment variables:

```yaml
processor:
  batch_size: 1000
  parallel_workers: 4
  timeout_seconds: 30

logger:
  level: info
  format: json
  output: stdout

reporter:
  default_format: text
  include_stats: true
```

Environment variable overrides use the prefix `FP_`:

```bash
export FP_PROCESSOR_BATCH_SIZE=500
export FP_LOGGER_LEVEL=debug
```

## Project Structure

```
.
├── cmd/fileprocessor/    # CLI entry points (Cobra commands)
├── internal/
│   ├── processor/        # Core processing pipeline
│   ├── parser/           # CSV and JSON parsers
│   ├── reporter/         # Report generation
│   ├── config/           # Configuration loading
│   └── logger/           # Structured logging
├── pkg/
│   ├── fileutils/        # File system utilities
│   ├── csvutils/         # CSV helper functions
│   └── jsonutils/        # JSON helper functions
├── data/                 # Sample data files
├── tests/                # Integration tests
└── docs/                 # Documentation
```

## Running Tests

```bash
go test ./...
go test ./tests/... -v
```

## License

MIT
