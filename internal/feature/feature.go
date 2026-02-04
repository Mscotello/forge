package feature

import (
	"database/sql"
	"fmt"
	"time"
)

// Create creates a new feature in the database.
func (db *DB) Create(f *Feature) error {
	result, err := db.conn.Exec(`
		INSERT INTO features (name, description, branch, worktree_path, git_root, status, current_phase)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, f.Name, f.Description, f.Branch, f.WorktreePath, f.GitRoot, f.Status, f.CurrentPhase)
	if err != nil {
		return fmt.Errorf("inserting feature: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("getting last insert id: %w", err)
	}

	f.ID = id
	return nil
}

// scanFeature scans a feature from a row, handling nullable fields.
func scanFeature(row interface{ Scan(...any) error }) (*Feature, error) {
	f := &Feature{}
	var closedAt, linearSyncedAt sql.NullTime
	var linearSynced int

	err := row.Scan(
		&f.ID, &f.Name, &f.Description, &f.Branch, &f.WorktreePath, &f.GitRoot,
		&f.Status, &f.CurrentPhase, &f.CreatedAt, &f.UpdatedAt, &closedAt,
		&f.LinearProjectID, &linearSynced, &linearSyncedAt,
	)
	if err != nil {
		return nil, err
	}

	if closedAt.Valid {
		f.ClosedAt = &closedAt.Time
	}
	f.LinearSynced = linearSynced == 1
	if linearSyncedAt.Valid {
		f.LinearSyncedAt = &linearSyncedAt.Time
	}

	return f, nil
}

const featureColumns = `id, name, description, branch, worktree_path, git_root, status, current_phase, created_at, updated_at, closed_at, linear_project_id, linear_synced, linear_synced_at`

// Get retrieves a feature by ID.
func (db *DB) Get(id int64) (*Feature, error) {
	row := db.conn.QueryRow(`SELECT `+featureColumns+` FROM features WHERE id = ?`, id)
	f, err := scanFeature(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying feature: %w", err)
	}
	return f, nil
}

// GetByWorktree retrieves the active feature for a worktree path.
func (db *DB) GetByWorktree(worktreePath string) (*Feature, error) {
	row := db.conn.QueryRow(`
		SELECT `+featureColumns+` FROM features
		WHERE worktree_path = ? AND status = 'active'
		ORDER BY created_at DESC LIMIT 1
	`, worktreePath)
	f, err := scanFeature(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying feature: %w", err)
	}
	return f, nil
}

// GetByName retrieves a feature by name.
func (db *DB) GetByName(name string) (*Feature, error) {
	row := db.conn.QueryRow(`
		SELECT `+featureColumns+` FROM features WHERE name = ?
		ORDER BY created_at DESC LIMIT 1
	`, name)
	f, err := scanFeature(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying feature: %w", err)
	}
	return f, nil
}

// List returns all features, optionally filtered by status.
func (db *DB) List(status FeatureStatus) ([]Feature, error) {
	var rows *sql.Rows
	var err error

	if status == "" {
		rows, err = db.conn.Query(`SELECT ` + featureColumns + ` FROM features ORDER BY created_at DESC`)
	} else {
		rows, err = db.conn.Query(`SELECT `+featureColumns+` FROM features WHERE status = ? ORDER BY created_at DESC`, status)
	}
	if err != nil {
		return nil, fmt.Errorf("querying features: %w", err)
	}
	defer rows.Close()

	var features []Feature
	for rows.Next() {
		f, err := scanFeature(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning feature: %w", err)
		}
		features = append(features, *f)
	}

	return features, rows.Err()
}

// Update updates a feature in the database.
func (db *DB) Update(f *Feature) error {
	f.UpdatedAt = time.Now()
	linearSynced := 0
	if f.LinearSynced {
		linearSynced = 1
	}
	_, err := db.conn.Exec(`
		UPDATE features SET name = ?, description = ?, branch = ?, status = ?, current_phase = ?,
		updated_at = ?, closed_at = ?, linear_project_id = ?, linear_synced = ?, linear_synced_at = ?
		WHERE id = ?
	`, f.Name, f.Description, f.Branch, f.Status, f.CurrentPhase, f.UpdatedAt, f.ClosedAt,
		f.LinearProjectID, linearSynced, f.LinearSyncedAt, f.ID)
	if err != nil {
		return fmt.Errorf("updating feature: %w", err)
	}
	return nil
}

// SetBranch updates the branch of a feature.
func (db *DB) SetBranch(featureID int64, branch string) error {
	_, err := db.conn.Exec(`
		UPDATE features SET branch = ?, updated_at = ?
		WHERE id = ?
	`, branch, time.Now(), featureID)
	if err != nil {
		return fmt.Errorf("setting branch: %w", err)
	}
	return nil
}

// CloseFeature marks a feature as completed and sets the closed timestamp.
func (db *DB) CloseFeature(id int64) error {
	now := time.Now()
	_, err := db.conn.Exec(`
		UPDATE features SET status = 'completed', closed_at = ?, updated_at = ?
		WHERE id = ?
	`, now, now, id)
	if err != nil {
		return fmt.Errorf("closing feature: %w", err)
	}
	return nil
}

// SetCurrentPhase updates the current phase of a feature.
func (db *DB) SetCurrentPhase(featureID int64, phaseNum int) error {
	_, err := db.conn.Exec(`
		UPDATE features SET current_phase = ?, updated_at = ?
		WHERE id = ?
	`, phaseNum, time.Now(), featureID)
	if err != nil {
		return fmt.Errorf("setting current phase: %w", err)
	}
	return nil
}

// ArchiveFeature marks a feature as archived.
func (db *DB) ArchiveFeature(id int64) error {
	now := time.Now()
	_, err := db.conn.Exec(`
		UPDATE features SET status = 'archived', updated_at = ?
		WHERE id = ?
	`, now, id)
	if err != nil {
		return fmt.Errorf("archiving feature: %w", err)
	}
	return nil
}

// SetLinearProjectID sets the Linear project ID for a feature.
func (db *DB) SetLinearProjectID(featureID int64, projectID string) error {
	_, err := db.conn.Exec(`
		UPDATE features SET linear_project_id = ?, updated_at = ?
		WHERE id = ?
	`, projectID, time.Now(), featureID)
	if err != nil {
		return fmt.Errorf("setting linear project id: %w", err)
	}
	return nil
}

// SetLinearSynced marks a feature as synced with Linear.
func (db *DB) SetLinearSynced(featureID int64, synced bool) error {
	now := time.Now()
	syncedInt := 0
	if synced {
		syncedInt = 1
	}
	_, err := db.conn.Exec(`
		UPDATE features SET linear_synced = ?, linear_synced_at = ?, updated_at = ?
		WHERE id = ?
	`, syncedInt, now, now, featureID)
	if err != nil {
		return fmt.Errorf("setting linear synced: %w", err)
	}
	return nil
}

// GetByLinearProjectID retrieves a feature by its Linear project ID.
func (db *DB) GetByLinearProjectID(projectID string) (*Feature, error) {
	row := db.conn.QueryRow(`
		SELECT `+featureColumns+` FROM features WHERE linear_project_id = ?
		ORDER BY created_at DESC LIMIT 1
	`, projectID)
	f, err := scanFeature(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying feature: %w", err)
	}
	return f, nil
}
