package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/Mscotello/forge/internal/feature"
	"github.com/Mscotello/forge/internal/git"
	"github.com/spf13/cobra"
)

var featureDescription string
var featureListStatus string

var featureCmd = &cobra.Command{
	Use:   "feature",
	Short: "Track multi-phase feature development",
	Long:  `Track features across multiple phases and pull requests.`,
}

var featureInitCmd = &cobra.Command{
	Use:   "init <name>",
	Short: "Initialize a new feature",
	Long: `Initialize a new feature for tracking.

Creates a feature record in the database with an initial phase.
The feature is associated with the current worktree.`,
	Example: `  forge feature init user-auth
  forge feature init payment-system --description "Stripe integration"`,
	Args: cobra.ExactArgs(1),
	RunE: runFeatureInit,
}

var featureStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current feature status",
	Long:  `Display the status of the feature in the current worktree.`,
	Args:  cobra.NoArgs,
	RunE:  runFeatureStatus,
}

var featureListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all features",
	Long: `List all tracked features across all worktrees.

Use --status to filter by feature status.`,
	Example: `  forge feature list                # List all features
  forge feature list --status active     # List only active features
  forge feature list --status completed  # List only completed features`,
	Args: cobra.NoArgs,
	RunE: runFeatureList,
}

var featureCloseCmd = &cobra.Command{
	Use:   "close",
	Short: "Mark the current feature as complete",
	Long:  `Mark the feature in the current worktree as completed.`,
	Args:  cobra.NoArgs,
	RunE:  runFeatureClose,
}

var featureArchiveCmd = &cobra.Command{
	Use:   "archive [name]",
	Short: "Archive a completed feature",
	Long: `Archive a feature to hide it from the default list.

If no name is provided, archives the feature in the current worktree.
Archived features can still be viewed with 'forge feature list --status archived'.`,
	Example: `  forge feature archive                    # Archive current feature
  forge feature archive my-old-feature     # Archive by name`,
	Args: cobra.MaximumNArgs(1),
	RunE: runFeatureArchive,
}

var featureBranchCmd = &cobra.Command{
	Use:   "branch [name]",
	Short: "Show or set the feature branch",
	Long: `Show or set the git branch associated with this feature.

If no branch name is provided, shows the current branch.
If a branch name is provided, updates the feature to use that branch.`,
	Example: `  forge feature branch          # Show current branch
  forge feature branch feat/new  # Set branch to feat/new`,
	Args: cobra.MaximumNArgs(1),
	RunE: runFeatureBranch,
}

var featureDescCmd = &cobra.Command{
	Use:   "desc <description>",
	Short: "Update feature description",
	Long: `Update the description of the current feature.

The description should provide a high-level overview of what the feature
accomplishes and any key architectural decisions.`,
	Example: `  forge feature desc "Implement OAuth2 authentication with JWT tokens"`,
	Args:    cobra.ExactArgs(1),
	RunE:    runFeatureDesc,
}

var phaseCmd = &cobra.Command{
	Use:   "phase",
	Short: "Manage feature phases",
	Long:  `Add, set, and update feature phases.`,
}

var phaseAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add a new phase",
	Long: `Add a new phase to the current feature.

Use --description to provide implementation details. Good descriptions enable
agents to work without additional context. Include:
  - Files to create/modify
  - Step-by-step implementation plan
  - Code patterns or snippets
  - Test/verification steps

Use markdown formatting for readability.`,
	Example: `  forge feature phase add "Database Schema"
  forge feature phase add "API Endpoints" --description "REST endpoints for user management"`,
	Args: cobra.ExactArgs(1),
	RunE: runPhaseAdd,
}

var phaseSetCmd = &cobra.Command{
	Use:   "set <phase-number>",
	Short: "Set the current phase",
	Long:  `Set the current phase number for the feature.`,
	Example: `  forge feature phase set 2`,
	Args:    cobra.ExactArgs(1),
	RunE:    runPhaseSet,
}

var phaseStatusCmd = &cobra.Command{
	Use:   "status <phase-number> <status>",
	Short: "Update phase status",
	Long: `Update the status of a phase.

Valid statuses: pending, in_progress, review, merged`,
	Example: `  forge feature phase status 1 in_progress
  forge feature phase status 2 review`,
	Args: cobra.ExactArgs(2),
	RunE: runPhaseStatus,
}

var phaseDescCmd = &cobra.Command{
	Use:   "desc <phase-number> <description>",
	Short: "Update phase description",
	Long: `Update the description of a phase.

Write descriptions that enable agents to implement the phase without additional
context. Use markdown formatting and include:

  - Files to create/modify with paths
  - Step-by-step implementation plan
  - Code patterns, function signatures, or snippets
  - Dependencies or prerequisites from earlier phases
  - Test/verification steps

Example structure:
  ### Files to modify:
  - internal/auth/jwt.go - Add token validation
  - cmd/login.go - Wire up auth middleware

  ### Implementation:
  1. Create JWT validation function
  2. Add middleware to router
  3. Update login handler

  ### Test:
  go test ./internal/auth/...`,
	Example: `  forge feature phase desc 2 "### Files\n- internal/auth/jwt.go\n\n### Steps\n1. Add token validation"`,
	Args:    cobra.ExactArgs(2),
	RunE:    runPhaseDesc,
}

var phaseShowCmd = &cobra.Command{
	Use:   "show <phase-number>",
	Short: "Show phase details",
	Long:  `Display detailed information about a specific phase.`,
	Example: `  forge feature phase show 2`,
	Args:    cobra.ExactArgs(1),
	RunE:    runPhaseShow,
}

var prCmd = &cobra.Command{
	Use:   "pr",
	Short: "Manage pull requests",
	Long:  `Link and manage pull requests for feature phases.`,
}

var prLinkCmd = &cobra.Command{
	Use:   "link <phase-number> <url>",
	Short: "Link a PR to a phase",
	Long:  `Link a pull request URL to a specific phase.`,
	Example: `  forge feature pr link 1 https://github.com/owner/repo/pull/123`,
	Args:    cobra.ExactArgs(2),
	RunE:    runPRLink,
}

var noteCmd = &cobra.Command{
	Use:   "note",
	Short: "Manage feature notes",
	Long: `Add and view notes for the current feature.

Notes capture context, learnings, and decisions during development.
They sync to Linear as project comments when using 'forge linear sync'.`,
}

var noteAddCmd = &cobra.Command{
	Use:   "add <text>",
	Short: "Add a note to the current feature",
	Long: `Add a note to capture context, learnings, or decisions.

Categories help organize notes:
  - context (default): Background information, requirements
  - learning: Things discovered during implementation
  - claude-md: Content to add to CLAUDE.md
  - decision: Architectural/design decisions`,
	Example: `  forge feature note add "Initial exploration complete"
  forge feature note add -c learning "Found that X uses Y pattern"
  forge feature note add -c decision "Using strategy pattern for extraction"`,
	Args: cobra.ExactArgs(1),
	RunE: runNoteAdd,
}

var noteListCmd = &cobra.Command{
	Use:   "list",
	Short: "List notes for the current feature",
	Long:  `Display all notes for the feature in the current worktree.`,
	Args:  cobra.NoArgs,
	RunE:  runNoteList,
}

var noteShowCmd = &cobra.Command{
	Use:     "show <id>",
	Short:   "Show a specific note",
	Long:    `Display the full content of a note by ID.`,
	Example: `  forge feature note show 5`,
	Args:    cobra.ExactArgs(1),
	RunE:    runNoteShow,
}

var noteRmCmd = &cobra.Command{
	Use:     "rm <id>",
	Short:   "Delete a note",
	Long:    `Delete a note by ID.`,
	Example: `  forge feature note rm 5`,
	Args:    cobra.ExactArgs(1),
	RunE:    runNoteRm,
}

var noteCategory string

func init() {
	rootCmd.AddCommand(featureCmd)

	featureCmd.AddCommand(featureInitCmd)
	featureCmd.AddCommand(featureStatusCmd)
	featureCmd.AddCommand(featureListCmd)
	featureCmd.AddCommand(featureCloseCmd)
	featureCmd.AddCommand(featureArchiveCmd)
	featureCmd.AddCommand(featureBranchCmd)
	featureCmd.AddCommand(featureDescCmd)
	featureCmd.AddCommand(phaseCmd)
	featureCmd.AddCommand(prCmd)
	featureCmd.AddCommand(noteCmd)

	phaseCmd.AddCommand(phaseAddCmd)
	phaseCmd.AddCommand(phaseSetCmd)
	phaseCmd.AddCommand(phaseStatusCmd)
	phaseCmd.AddCommand(phaseDescCmd)
	phaseCmd.AddCommand(phaseShowCmd)

	prCmd.AddCommand(prLinkCmd)

	noteCmd.AddCommand(noteAddCmd)
	noteCmd.AddCommand(noteListCmd)
	noteCmd.AddCommand(noteShowCmd)
	noteCmd.AddCommand(noteRmCmd)

	featureInitCmd.Flags().StringVarP(&featureDescription, "description", "d", "", "Feature description")
	noteAddCmd.Flags().StringVarP(&noteCategory, "category", "c", "context", "Note category (context, learning, claude-md, decision)")
	featureListCmd.Flags().StringVarP(&featureListStatus, "status", "s", "", "Filter by status (active, completed, archived)")
	phaseAddCmd.Flags().StringVarP(&featureDescription, "description", "d", "", "Phase description")
}

func openDB() (*feature.DB, error) {
	return feature.OpenDefault()
}

func getCurrentFeature(db *feature.DB) (*feature.Feature, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting cwd: %w", err)
	}

	f, err := db.GetByWorktree(cwd)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, fmt.Errorf("no active feature in current directory")
	}
	return f, nil
}

func runFeatureInit(cmd *cobra.Command, args []string) error {
	name := args[0]

	gitRoot, err := git.FindRoot()
	if err != nil {
		return fmt.Errorf("finding git root: %w", err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting cwd: %w", err)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	// Check if feature already exists for this worktree
	existing, err := db.GetByWorktree(cwd)
	if err != nil {
		return fmt.Errorf("checking existing feature: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("feature %q already active in this worktree", existing.Name)
	}

	// Get current branch
	branch, err := git.CurrentBranch()
	if err != nil {
		branch = "" // Non-fatal, just won't have branch info
	}

	// Create feature record
	f := &feature.Feature{
		Name:         name,
		Description:  featureDescription,
		Branch:       branch,
		WorktreePath: cwd,
		GitRoot:      gitRoot,
		Status:       feature.FeatureStatusActive,
		CurrentPhase: 1,
	}
	if err := db.Create(f); err != nil {
		return fmt.Errorf("creating feature: %w", err)
	}

	// Create initial phase
	phase := &feature.Phase{
		FeatureID:   f.ID,
		Name:        "Initial",
		Description: feature.DefaultInitialPhaseDescription(),
		Status:      feature.PhaseStatusPending,
	}
	if err := db.AddPhase(phase); err != nil {
		return fmt.Errorf("creating initial phase: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Initialized feature %q\n", name)
	fmt.Fprintf(os.Stderr, "  Worktree: %s\n", cwd)
	if branch != "" {
		fmt.Fprintf(os.Stderr, "  Branch:   %s\n", branch)
	}
	fmt.Printf("%d\n", f.ID)
	return nil
}

func runFeatureStatus(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	phases, err := db.ListPhases(f.ID)
	if err != nil {
		return fmt.Errorf("listing phases: %w", err)
	}

	fmt.Printf("Feature: %s\n", f.Name)
	fmt.Printf("Status:  %s\n", f.Status)
	if f.Branch != "" {
		fmt.Printf("Branch:  %s\n", f.Branch)
	}
	fmt.Printf("Phase:   %d of %d\n", f.CurrentPhase, len(phases))
	if f.Description != "" {
		fmt.Printf("Desc:    %s\n", f.Description)
	}
	fmt.Println()
	fmt.Println("Phases:")

	for _, p := range phases {
		marker := " "
		if p.PhaseNumber == f.CurrentPhase {
			marker = "*"
		}
		fmt.Printf("  %s %d. %s [%s]\n", marker, p.PhaseNumber, p.Name, p.Status)

		// List PRs for this phase
		prs, err := db.ListPRs(p.ID)
		if err != nil {
			return fmt.Errorf("listing prs: %w", err)
		}
		for _, pr := range prs {
			fmt.Printf("      PR #%d: %s [%s]\n", pr.PRNumber, pr.URL, pr.Status)
		}
	}

	return nil
}

func runFeatureList(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	status := feature.FeatureStatus(featureListStatus)
	features, err := db.List(status)
	if err != nil {
		return fmt.Errorf("listing features: %w", err)
	}

	if len(features) == 0 {
		fmt.Println("No features found.")
		return nil
	}

	// Find max lengths for alignment
	maxName := 0
	maxStatus := 0
	for _, f := range features {
		if len(f.Name) > maxName {
			maxName = len(f.Name)
		}
		if len(f.Status) > maxStatus {
			maxStatus = len(f.Status)
		}
	}

	for _, f := range features {
		fmt.Printf("%-*s  %-*s  Phase %d  %s\n", maxName, f.Name, maxStatus, f.Status, f.CurrentPhase, f.WorktreePath)
	}

	return nil
}

func runFeatureClose(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	if err := db.CloseFeature(f.ID); err != nil {
		return fmt.Errorf("closing feature: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Closed feature %q\n", f.Name)
	return nil
}

func runFeatureArchive(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	var f *feature.Feature
	if len(args) > 0 {
		// Archive by name
		f, err = db.GetByName(args[0])
		if err != nil {
			return fmt.Errorf("getting feature: %w", err)
		}
		if f == nil {
			return fmt.Errorf("feature not found: %s", args[0])
		}
	} else {
		// Archive current feature
		f, err = getCurrentFeature(db)
		if err != nil {
			return err
		}
	}

	if err := db.ArchiveFeature(f.ID); err != nil {
		return fmt.Errorf("archiving feature: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Archived feature %q\n", f.Name)
	return nil
}

func runFeatureBranch(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	if len(args) == 0 {
		// Show current branch
		if f.Branch == "" {
			fmt.Println("No branch set")
		} else {
			fmt.Println(f.Branch)
		}
		return nil
	}

	// Set new branch
	branch := args[0]
	if err := db.SetBranch(f.ID, branch); err != nil {
		return fmt.Errorf("setting branch: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Set branch to %s\n", branch)
	return nil
}

func runFeatureDesc(cmd *cobra.Command, args []string) error {
	description := args[0]

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	f.Description = description
	if err := db.Update(f); err != nil {
		return fmt.Errorf("updating feature: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Updated feature description\n")
	return nil
}

func runPhaseAdd(cmd *cobra.Command, args []string) error {
	name := args[0]

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	phase := &feature.Phase{
		FeatureID:   f.ID,
		Name:        name,
		Description: featureDescription,
		Status:      feature.PhaseStatusPending,
	}
	if err := db.AddPhase(phase); err != nil {
		return fmt.Errorf("adding phase: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Added phase %d: %s\n", phase.PhaseNumber, name)
	fmt.Printf("%d\n", phase.ID)
	return nil
}

func runPhaseSet(cmd *cobra.Command, args []string) error {
	phaseNum, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid phase number: %w", err)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	// Verify phase exists
	phase, err := db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return fmt.Errorf("getting phase: %w", err)
	}
	if phase == nil {
		return fmt.Errorf("phase %d does not exist", phaseNum)
	}

	if err := db.SetCurrentPhase(f.ID, phaseNum); err != nil {
		return fmt.Errorf("setting current phase: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Set current phase to %d: %s\n", phaseNum, phase.Name)
	return nil
}

func runPhaseStatus(cmd *cobra.Command, args []string) error {
	phaseNum, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid phase number: %w", err)
	}

	status := feature.PhaseStatus(args[1])
	switch status {
	case feature.PhaseStatusPending, feature.PhaseStatusInProgress, feature.PhaseStatusReview, feature.PhaseStatusMerged:
		// valid
	default:
		return fmt.Errorf("invalid status %q (valid: pending, in_progress, review, merged)", args[1])
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	if err := db.UpdatePhaseStatus(f.ID, phaseNum, status); err != nil {
		return fmt.Errorf("updating phase status: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Updated phase %d status to %s\n", phaseNum, status)
	return nil
}

func runPhaseDesc(cmd *cobra.Command, args []string) error {
	phaseNum, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid phase number: %w", err)
	}
	description := args[1]

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	phase, err := db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return fmt.Errorf("getting phase: %w", err)
	}
	if phase == nil {
		return fmt.Errorf("phase %d does not exist", phaseNum)
	}

	phase.Description = description
	if err := db.UpdatePhase(phase); err != nil {
		return fmt.Errorf("updating phase: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Updated phase %d description\n", phaseNum)
	return nil
}

func runPhaseShow(cmd *cobra.Command, args []string) error {
	phaseNum, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid phase number: %w", err)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	phase, err := db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return fmt.Errorf("getting phase: %w", err)
	}
	if phase == nil {
		return fmt.Errorf("phase %d does not exist", phaseNum)
	}

	prs, err := db.ListPRs(phase.ID)
	if err != nil {
		return fmt.Errorf("listing prs: %w", err)
	}

	fmt.Printf("Phase %d: %s\n", phase.PhaseNumber, phase.Name)
	fmt.Printf("Status: %s\n", phase.Status)
	fmt.Printf("Created: %s\n", phase.CreatedAt.Format("2006-01-02 15:04"))
	fmt.Printf("Updated: %s\n", phase.UpdatedAt.Format("2006-01-02 15:04"))
	fmt.Println()
	if phase.Description != "" {
		fmt.Println("Description:")
		fmt.Println(phase.Description)
		fmt.Println()
	}
	if len(prs) > 0 {
		fmt.Println("Pull Requests:")
		for _, pr := range prs {
			fmt.Printf("  #%d: %s [%s]\n", pr.PRNumber, pr.URL, pr.Status)
		}
	}

	return nil
}

func runPRLink(cmd *cobra.Command, args []string) error {
	phaseNum, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid phase number: %w", err)
	}
	url := args[1]

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	phase, err := db.GetPhaseByNumber(f.ID, phaseNum)
	if err != nil {
		return fmt.Errorf("getting phase: %w", err)
	}
	if phase == nil {
		return fmt.Errorf("phase %d does not exist", phaseNum)
	}

	pr := &feature.PR{
		PhaseID: phase.ID,
		URL:     url,
		Status:  feature.PRStatusOpen,
	}
	if err := db.LinkPR(pr); err != nil {
		return fmt.Errorf("linking pr: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Linked PR #%d to phase %d\n", pr.PRNumber, phaseNum)
	return nil
}

func runNoteAdd(cmd *cobra.Command, args []string) error {
	content := args[0]

	// Validate category
	category := feature.NoteCategory(noteCategory)
	switch category {
	case feature.NoteCategoryContext, feature.NoteCategoryLearning, feature.NoteCategoryClaudeMD, feature.NoteCategoryDecision:
		// valid
	default:
		return fmt.Errorf("invalid category %q (valid: context, learning, claude-md, decision)", noteCategory)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	note := &feature.Note{
		FeatureID: f.ID,
		Content:   content,
		Category:  category,
	}
	if err := db.AddNote(note); err != nil {
		return fmt.Errorf("adding note: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Added note #%d [%s]\n", note.ID, category)
	fmt.Printf("%d\n", note.ID)
	return nil
}

func runNoteList(cmd *cobra.Command, args []string) error {
	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	f, err := getCurrentFeature(db)
	if err != nil {
		return err
	}

	notes, err := db.ListNotes(f.ID)
	if err != nil {
		return fmt.Errorf("listing notes: %w", err)
	}

	if len(notes) == 0 {
		fmt.Println("No notes found.")
		return nil
	}

	for _, n := range notes {
		// Truncate content for display
		content := n.Content
		if len(content) > 60 {
			content = content[:57] + "..."
		}
		syncMarker := ""
		if n.LinearCommentID != "" {
			syncMarker = " [synced]"
		}
		fmt.Printf("#%-4d [%-10s] %s%s\n", n.ID, n.Category, content, syncMarker)
	}

	return nil
}

func runNoteShow(cmd *cobra.Command, args []string) error {
	noteID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid note ID: %w", err)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	note, err := db.GetNote(noteID)
	if err != nil {
		return fmt.Errorf("getting note: %w", err)
	}

	fmt.Printf("Note #%d\n", note.ID)
	fmt.Printf("Category: %s\n", note.Category)
	fmt.Printf("Created:  %s\n", note.CreatedAt.Format("2006-01-02 15:04"))
	if note.LinearCommentID != "" {
		fmt.Printf("Linear:   synced\n")
	}
	fmt.Println()
	fmt.Println(note.Content)

	return nil
}

func runNoteRm(cmd *cobra.Command, args []string) error {
	noteID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid note ID: %w", err)
	}

	db, err := openDB()
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	if err := db.DeleteNote(noteID); err != nil {
		return fmt.Errorf("deleting note: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Deleted note #%d\n", noteID)
	return nil
}
