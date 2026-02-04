package linear

import (
	"context"
	"fmt"

	"github.com/Mscotello/forge/internal/config"
)

// AuthStatus represents the Linear authentication status.
type AuthStatus struct {
	Connected bool    `json:"connected"`
	User      *User   `json:"user,omitempty"`
	Team      *Team   `json:"team,omitempty"`
	Enabled   bool    `json:"enabled"`
	HasAPIKey bool    `json:"has_api_key"`
	HasTeamID bool    `json:"has_team_id"`
}

// ValidateAPIKey tests an API key by fetching the viewer.
func ValidateAPIKey(ctx context.Context, apiKey string) (*User, error) {
	client := NewClient(apiKey)
	return client.GetViewer(ctx)
}

// GetAuthStatus returns the current Linear authentication status.
func GetAuthStatus(ctx context.Context) (*AuthStatus, error) {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	status := &AuthStatus{
		Enabled:   cfg.Linear.Enabled,
		HasAPIKey: cfg.Linear.APIKey != "",
		HasTeamID: cfg.Linear.TeamID != "",
	}

	if cfg.Linear.APIKey == "" {
		return status, nil
	}

	client := NewClient(cfg.Linear.APIKey)

	// Try to get the authenticated user
	user, err := client.GetViewer(ctx)
	if err != nil {
		return status, nil // Return status without user on auth failure
	}

	status.Connected = true
	status.User = user

	// Try to get the configured team
	if cfg.Linear.TeamID != "" {
		team, err := client.GetTeam(ctx, cfg.Linear.TeamID)
		if err == nil {
			status.Team = team
		}
	}

	return status, nil
}

// ClientFromConfig creates a Linear client from the global config.
// Returns an error if Linear is not configured.
func ClientFromConfig() (*Client, error) {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}

	if cfg.Linear.APIKey == "" {
		return nil, fmt.Errorf("Linear API key not configured (run 'forge linear auth' to set up)")
	}

	return NewClient(cfg.Linear.APIKey), nil
}

// TeamIDFromConfig returns the configured team ID.
func TeamIDFromConfig() (string, error) {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return "", fmt.Errorf("loading config: %w", err)
	}

	if cfg.Linear.TeamID == "" {
		return "", fmt.Errorf("Linear team not configured (run 'forge linear auth' to set up)")
	}

	return cfg.Linear.TeamID, nil
}

// SaveCredentials saves Linear API credentials to the global config.
func SaveCredentials(apiKey, teamID string, enabled bool) error {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	cfg.Linear.APIKey = apiKey
	cfg.Linear.TeamID = teamID
	cfg.Linear.Enabled = enabled

	if err := config.SaveGlobalConfig(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	return nil
}
