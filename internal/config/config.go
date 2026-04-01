package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all configuration for the file processor.
type Config struct {
	Processor ProcessorConfig `yaml:"processor"`
	Logger    LoggerConfig    `yaml:"logger"`
	Reporter  ReporterConfig  `yaml:"reporter"`
}

// ProcessorConfig holds processing pipeline settings.
type ProcessorConfig struct {
	BatchSize       int `yaml:"batch_size"`
	ParallelWorkers int `yaml:"parallel_workers"`
	TimeoutSeconds  int `yaml:"timeout_seconds"`
}

// LoggerConfig holds logging settings.
type LoggerConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// ReporterConfig holds report generation settings.
type ReporterConfig struct {
	DefaultFormat string `yaml:"default_format"`
	IncludeStats  bool   `yaml:"include_stats"`
}

// Default returns a Config with sensible defaults.
func Default() *Config {
	return &Config{
		Processor: ProcessorConfig{
			BatchSize:       1000,
			ParallelWorkers: 4,
			TimeoutSeconds:  30,
		},
		Logger: LoggerConfig{
			Level:  "info",
			Format: "text",
			Output: "stdout",
		},
		Reporter: ReporterConfig{
			DefaultFormat: "text",
			IncludeStats:  true,
		},
	}
}

// Load loads configuration from a YAML file (if it exists) and overrides with
// environment variables prefixed with FP_.
// If configPath is empty or the file does not exist, defaults are used.
func Load(configPath string) (*Config, error) {
	cfg := Default()

	if configPath != "" {
		if _, err := os.Stat(configPath); err == nil {
			if err := loadYAML(configPath, cfg); err != nil {
				return nil, fmt.Errorf("failed to load config file: %w", err)
			}
		}
	}

	// Override with environment variables
	applyEnvOverrides(cfg)

	return cfg, nil
}

// applyEnvOverrides reads FP_* environment variables and applies them to cfg.
func applyEnvOverrides(cfg *Config) {
	if v := envStr("FP_PROCESSOR_BATCH_SIZE"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			cfg.Processor.BatchSize = i
		}
	}
	if v := envStr("FP_PROCESSOR_PARALLEL_WORKERS"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			cfg.Processor.ParallelWorkers = i
		}
	}
	if v := envStr("FP_PROCESSOR_TIMEOUT_SECONDS"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			cfg.Processor.TimeoutSeconds = i
		}
	}
	if v := envStr("FP_LOGGER_LEVEL"); v != "" {
		cfg.Logger.Level = v
	}
	if v := envStr("FP_LOGGER_FORMAT"); v != "" {
		cfg.Logger.Format = v
	}
	if v := envStr("FP_LOGGER_OUTPUT"); v != "" {
		cfg.Logger.Output = v
	}
	if v := envStr("FP_REPORTER_DEFAULT_FORMAT"); v != "" {
		cfg.Reporter.DefaultFormat = v
	}
	if v := envStr("FP_REPORTER_INCLUDE_STATS"); v != "" {
		cfg.Reporter.IncludeStats = strings.ToLower(v) == "true" || v == "1"
	}
}

func envStr(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

// loadYAML is a minimal YAML parser for simple key: value configs.
// For production use, replace with gopkg.in/yaml.v3.
func loadYAML(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Simple flat key: value parsing (no nested sections)
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch key {
		case "batch_size":
			if i, err := strconv.Atoi(val); err == nil {
				cfg.Processor.BatchSize = i
			}
		case "parallel_workers":
			if i, err := strconv.Atoi(val); err == nil {
				cfg.Processor.ParallelWorkers = i
			}
		case "timeout_seconds":
			if i, err := strconv.Atoi(val); err == nil {
				cfg.Processor.TimeoutSeconds = i
			}
		case "level":
			cfg.Logger.Level = val
		case "format":
			cfg.Logger.Format = val
		case "output":
			cfg.Logger.Output = val
		case "default_format":
			cfg.Reporter.DefaultFormat = val
		case "include_stats":
			cfg.Reporter.IncludeStats = val == "true" || val == "1"
		}
	}
	return nil
}
