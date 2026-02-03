package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the .forge.yaml configuration.
type Config struct {
	Worktree WorktreeConfig `yaml:"worktree"`
}

// WorktreeConfig holds worktree-related settings.
type WorktreeConfig struct {
	Dir   string   `yaml:"dir"`
	Copy  []string `yaml:"copy"`
	Hooks []string `yaml:"hooks"`
}

// CIConfig represents the .forge-ci.yaml configuration.
type CIConfig struct {
	CI CISettings `yaml:"ci"`
}

// CISettings holds CI-related settings.
type CISettings struct {
	Workflow    string            `yaml:"workflow"`
	DefaultJobs []string          `yaml:"default_jobs"`
	SkipJobs    []string          `yaml:"skip_jobs"`
	Env         map[string]string `yaml:"env"`
}

// DefaultConfig returns a config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Worktree: WorktreeConfig{
			Dir:   "worktrees",
			Copy:  []string{},
			Hooks: []string{},
		},
	}
}

// Load reads the .forge.yaml config from the given git root.
// Returns default config if the file doesn't exist.
func Load(gitRoot string) (*Config, error) {
	configPath := filepath.Join(gitRoot, ".forge.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	// Apply defaults for empty values
	if cfg.Worktree.Dir == "" {
		cfg.Worktree.Dir = "worktrees"
	}

	return cfg, nil
}

// DefaultCIConfig returns a CI config with sensible defaults.
func DefaultCIConfig() *CIConfig {
	return &CIConfig{
		CI: CISettings{
			Workflow:    "",
			DefaultJobs: []string{},
			SkipJobs:    []string{},
			Env:         map[string]string{},
		},
	}
}

// LoadCIConfig reads the .forge-ci.yaml config from the given git root.
// Returns default config if the file doesn't exist.
func LoadCIConfig(gitRoot string) (*CIConfig, error) {
	configPath := filepath.Join(gitRoot, ".forge-ci.yaml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultCIConfig(), nil
		}
		return nil, err
	}

	cfg := DefaultCIConfig()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
