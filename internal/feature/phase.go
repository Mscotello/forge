package feature

import (
	"database/sql"
	"fmt"
	"time"
)

const phaseColumns = `id, feature_id, phase_number, name, description, status, created_at, updated_at, linear_issue_id, linear_synced`

// scanPhase scans a phase from a row, handling nullable fields.
func scanPhase(row interface{ Scan(...any) error }) (*Phase, error) {
	p := &Phase{}
	var linearSynced int

	err := row.Scan(
		&p.ID, &p.FeatureID, &p.PhaseNumber, &p.Name, &p.Description,
		&p.Status, &p.CreatedAt, &p.UpdatedAt, &p.LinearIssueID, &linearSynced,
	)
	if err != nil {
		return nil, err
	}

	p.LinearSynced = linearSynced == 1
	return p, nil
}

// AddPhase adds a new phase to a feature.
func (db *DB) AddPhase(p *Phase) error {
	// Get the next phase number
	var maxPhase sql.NullInt64
	err := db.conn.QueryRow(`
		SELECT MAX(phase_number) FROM phases WHERE feature_id = ?
	`, p.FeatureID).Scan(&maxPhase)
	if err != nil {
		return fmt.Errorf("getting max phase number: %w", err)
	}

	if maxPhase.Valid {
		p.PhaseNumber = int(maxPhase.Int64) + 1
	} else {
		p.PhaseNumber = 1
	}

	result, err := db.conn.Exec(`
		INSERT INTO phases (feature_id, phase_number, name, description, status)
		VALUES (?, ?, ?, ?, ?)
	`, p.FeatureID, p.PhaseNumber, p.Name, p.Description, p.Status)
	if err != nil {
		return fmt.Errorf("inserting phase: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("getting last insert id: %w", err)
	}

	p.ID = id
	return nil
}

// GetPhase retrieves a phase by ID.
func (db *DB) GetPhase(id int64) (*Phase, error) {
	row := db.conn.QueryRow(`SELECT `+phaseColumns+` FROM phases WHERE id = ?`, id)
	p, err := scanPhase(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying phase: %w", err)
	}
	return p, nil
}

// GetPhaseByNumber retrieves a phase by feature ID and phase number.
func (db *DB) GetPhaseByNumber(featureID int64, phaseNum int) (*Phase, error) {
	row := db.conn.QueryRow(`
		SELECT `+phaseColumns+` FROM phases WHERE feature_id = ? AND phase_number = ?
	`, featureID, phaseNum)
	p, err := scanPhase(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying phase: %w", err)
	}
	return p, nil
}

// ListPhases returns all phases for a feature.
func (db *DB) ListPhases(featureID int64) ([]Phase, error) {
	rows, err := db.conn.Query(`
		SELECT `+phaseColumns+` FROM phases WHERE feature_id = ? ORDER BY phase_number ASC
	`, featureID)
	if err != nil {
		return nil, fmt.Errorf("querying phases: %w", err)
	}
	defer rows.Close()

	var phases []Phase
	for rows.Next() {
		p, err := scanPhase(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning phase: %w", err)
		}
		phases = append(phases, *p)
	}

	return phases, rows.Err()
}

// UpdatePhase updates a phase in the database.
func (db *DB) UpdatePhase(p *Phase) error {
	p.UpdatedAt = time.Now()
	linearSynced := 0
	if p.LinearSynced {
		linearSynced = 1
	}
	_, err := db.conn.Exec(`
		UPDATE phases SET name = ?, description = ?, status = ?, updated_at = ?,
		linear_issue_id = ?, linear_synced = ?
		WHERE id = ?
	`, p.Name, p.Description, p.Status, p.UpdatedAt, p.LinearIssueID, linearSynced, p.ID)
	if err != nil {
		return fmt.Errorf("updating phase: %w", err)
	}
	return nil
}

// UpdatePhaseStatus updates just the status of a phase.
func (db *DB) UpdatePhaseStatus(featureID int64, phaseNum int, status PhaseStatus) error {
	_, err := db.conn.Exec(`
		UPDATE phases SET status = ?, updated_at = ?
		WHERE feature_id = ? AND phase_number = ?
	`, status, time.Now(), featureID, phaseNum)
	if err != nil {
		return fmt.Errorf("updating phase status: %w", err)
	}
	return nil
}

// SetLinearIssueID sets the Linear issue ID for a phase.
func (db *DB) SetLinearIssueID(phaseID int64, issueID string) error {
	_, err := db.conn.Exec(`
		UPDATE phases SET linear_issue_id = ?, updated_at = ?
		WHERE id = ?
	`, issueID, time.Now(), phaseID)
	if err != nil {
		return fmt.Errorf("setting linear issue id: %w", err)
	}
	return nil
}

// SetPhaseSynced marks a phase as synced with Linear.
func (db *DB) SetPhaseSynced(phaseID int64, synced bool) error {
	syncedInt := 0
	if synced {
		syncedInt = 1
	}
	_, err := db.conn.Exec(`
		UPDATE phases SET linear_synced = ?, updated_at = ?
		WHERE id = ?
	`, syncedInt, time.Now(), phaseID)
	if err != nil {
		return fmt.Errorf("setting phase synced: %w", err)
	}
	return nil
}

// GetPhaseByLinearIssueID retrieves a phase by its Linear issue ID.
func (db *DB) GetPhaseByLinearIssueID(issueID string) (*Phase, error) {
	row := db.conn.QueryRow(`SELECT `+phaseColumns+` FROM phases WHERE linear_issue_id = ?`, issueID)
	p, err := scanPhase(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying phase: %w", err)
	}
	return p, nil
}
