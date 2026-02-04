package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// GlobalConfig represents the user's global forge configuration.
// Stored at ~/.config/forge/config.yaml (or platform equivalent).
type GlobalConfig struct {
	Linear LinearConfig `yaml:"linear"`
}

// LinearConfig holds Linear API settings.
type LinearConfig struct {
	APIKey  string `yaml:"api_key"`
	TeamID  string `yaml:"team_id"`
	Enabled bool   `yaml:"enabled"`
}

// DefaultGlobalConfig returns a global config with sensible defaults.
func DefaultGlobalConfig() *GlobalConfig {
	return &GlobalConfig{
		Linear: LinearConfig{
			Enabled: false,
		},
	}
}

// GlobalConfigPath returns the path to the global config file.
func GlobalConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, "forge", "config.yaml"), nil
}

// LoadGlobalConfig reads the global config file.
// Returns default config if the file doesn't exist.
// Environment variables override file values:
//   - FORGE_LINEAR_API_KEY
//   - FORGE_LINEAR_TEAM_ID
//   - FORGE_LINEAR_ENABLED
func LoadGlobalConfig() (*GlobalConfig, error) {
	configPath, err := GlobalConfigPath()
	if err != nil {
		return nil, err
	}

	cfg := DefaultGlobalConfig()

	data, err := os.ReadFile(configPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if err == nil {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	}

	// Environment variables override file values
	if apiKey := os.Getenv("FORGE_LINEAR_API_KEY"); apiKey != "" {
		cfg.Linear.APIKey = apiKey
	}
	if teamID := os.Getenv("FORGE_LINEAR_TEAM_ID"); teamID != "" {
		cfg.Linear.TeamID = teamID
	}
	if enabled := os.Getenv("FORGE_LINEAR_ENABLED"); enabled == "true" || enabled == "1" {
		cfg.Linear.Enabled = true
	}

	return cfg, nil
}

// SaveGlobalConfig writes the global config to disk.
func SaveGlobalConfig(cfg *GlobalConfig) error {
	configPath, err := GlobalConfigPath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0600) // Restrictive permissions for API key
}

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
