package linear

import (
	"context"
	"os"
	"testing"
)

// TestClientIntegration tests the Linear client against the real API.
// Set FORGE_LINEAR_API_KEY environment variable to run this test.
func TestClientIntegration(t *testing.T) {
	apiKey := os.Getenv("FORGE_LINEAR_API_KEY")
	if apiKey == "" {
		t.Skip("FORGE_LINEAR_API_KEY not set, skipping integration test")
	}

	ctx := context.Background()
	client := NewClient(apiKey)

	t.Run("GetViewer", func(t *testing.T) {
		user, err := client.GetViewer(ctx)
		if err != nil {
			t.Fatalf("GetViewer failed: %v", err)
		}
		if user.ID == "" {
			t.Error("expected user ID to be set")
		}
		if user.Email == "" {
			t.Error("expected user email to be set")
		}
		t.Logf("Authenticated as: %s (%s)", user.Name, user.Email)
	})

	t.Run("GetTeams", func(t *testing.T) {
		teams, err := client.GetTeams(ctx)
		if err != nil {
			t.Fatalf("GetTeams failed: %v", err)
		}
		if len(teams) == 0 {
			t.Skip("No teams found")
		}
		t.Logf("Found %d teams:", len(teams))
		for _, team := range teams {
			t.Logf("  - %s (%s)", team.Name, team.Key)
		}
	})

	t.Run("GetWorkflowStates", func(t *testing.T) {
		teams, err := client.GetTeams(ctx)
		if err != nil {
			t.Fatalf("GetTeams failed: %v", err)
		}
		if len(teams) == 0 {
			t.Skip("No teams found")
		}

		states, err := client.GetWorkflowStates(ctx, teams[0].ID)
		if err != nil {
			t.Fatalf("GetWorkflowStates failed: %v", err)
		}
		t.Logf("Workflow states for team %s:", teams[0].Name)
		for _, state := range states {
			t.Logf("  - %s (%s)", state.Name, state.Type)
		}
	})
}

func TestNewClient(t *testing.T) {
	client := NewClient("test-api-key")
	if client == nil {
		t.Fatal("expected client to be created")
	}
	if client.apiKey != "test-api-key" {
		t.Errorf("expected apiKey to be 'test-api-key', got %s", client.apiKey)
	}
}
