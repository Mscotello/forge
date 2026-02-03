package feature

import (
	"database/sql"
	"fmt"
	"time"
)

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
	p := &Phase{}
	err := db.conn.QueryRow(`
		SELECT id, feature_id, phase_number, name, description, status, created_at, updated_at
		FROM phases WHERE id = ?
	`, id).Scan(&p.ID, &p.FeatureID, &p.PhaseNumber, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt)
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
	p := &Phase{}
	err := db.conn.QueryRow(`
		SELECT id, feature_id, phase_number, name, description, status, created_at, updated_at
		FROM phases WHERE feature_id = ? AND phase_number = ?
	`, featureID, phaseNum).Scan(&p.ID, &p.FeatureID, &p.PhaseNumber, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt)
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
		SELECT id, feature_id, phase_number, name, description, status, created_at, updated_at
		FROM phases WHERE feature_id = ? ORDER BY phase_number ASC
	`, featureID)
	if err != nil {
		return nil, fmt.Errorf("querying phases: %w", err)
	}
	defer rows.Close()

	var phases []Phase
	for rows.Next() {
		p := Phase{}
		if err := rows.Scan(&p.ID, &p.FeatureID, &p.PhaseNumber, &p.Name, &p.Description, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning phase: %w", err)
		}
		phases = append(phases, p)
	}

	return phases, rows.Err()
}

// UpdatePhase updates a phase in the database.
func (db *DB) UpdatePhase(p *Phase) error {
	p.UpdatedAt = time.Now()
	_, err := db.conn.Exec(`
		UPDATE phases SET name = ?, description = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, p.Name, p.Description, p.Status, p.UpdatedAt, p.ID)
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
