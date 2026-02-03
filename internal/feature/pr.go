package feature

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
)

// prNumberRegex extracts PR number from GitHub URLs.
var prNumberRegex = regexp.MustCompile(`/pull/(\d+)`)

// LinkPR links a PR to a phase.
func (db *DB) LinkPR(pr *PR) error {
	// Extract PR number from URL if not provided
	if pr.PRNumber == 0 {
		if matches := prNumberRegex.FindStringSubmatch(pr.URL); len(matches) > 1 {
			pr.PRNumber, _ = strconv.Atoi(matches[1])
		}
	}

	result, err := db.conn.Exec(`
		INSERT INTO prs (phase_id, url, title, status, pr_number)
		VALUES (?, ?, ?, ?, ?)
	`, pr.PhaseID, pr.URL, pr.Title, pr.Status, pr.PRNumber)
	if err != nil {
		return fmt.Errorf("inserting pr: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("getting last insert id: %w", err)
	}

	pr.ID = id
	return nil
}

// GetPR retrieves a PR by ID.
func (db *DB) GetPR(id int64) (*PR, error) {
	pr := &PR{}
	err := db.conn.QueryRow(`
		SELECT id, phase_id, url, title, status, pr_number, created_at
		FROM prs WHERE id = ?
	`, id).Scan(&pr.ID, &pr.PhaseID, &pr.URL, &pr.Title, &pr.Status, &pr.PRNumber, &pr.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying pr: %w", err)
	}
	return pr, nil
}

// ListPRs returns all PRs for a phase.
func (db *DB) ListPRs(phaseID int64) ([]PR, error) {
	rows, err := db.conn.Query(`
		SELECT id, phase_id, url, title, status, pr_number, created_at
		FROM prs WHERE phase_id = ? ORDER BY created_at ASC
	`, phaseID)
	if err != nil {
		return nil, fmt.Errorf("querying prs: %w", err)
	}
	defer rows.Close()

	var prs []PR
	for rows.Next() {
		pr := PR{}
		if err := rows.Scan(&pr.ID, &pr.PhaseID, &pr.URL, &pr.Title, &pr.Status, &pr.PRNumber, &pr.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning pr: %w", err)
		}
		prs = append(prs, pr)
	}

	return prs, rows.Err()
}

// ListPRsForFeature returns all PRs for a feature (across all phases).
func (db *DB) ListPRsForFeature(featureID int64) ([]PR, error) {
	rows, err := db.conn.Query(`
		SELECT prs.id, prs.phase_id, prs.url, prs.title, prs.status, prs.pr_number, prs.created_at
		FROM prs
		JOIN phases ON prs.phase_id = phases.id
		WHERE phases.feature_id = ?
		ORDER BY phases.phase_number ASC, prs.created_at ASC
	`, featureID)
	if err != nil {
		return nil, fmt.Errorf("querying prs: %w", err)
	}
	defer rows.Close()

	var prs []PR
	for rows.Next() {
		pr := PR{}
		if err := rows.Scan(&pr.ID, &pr.PhaseID, &pr.URL, &pr.Title, &pr.Status, &pr.PRNumber, &pr.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning pr: %w", err)
		}
		prs = append(prs, pr)
	}

	return prs, rows.Err()
}

// UpdatePRStatus updates the status of a PR.
func (db *DB) UpdatePRStatus(id int64, status PRStatus) error {
	_, err := db.conn.Exec(`
		UPDATE prs SET status = ? WHERE id = ?
	`, status, id)
	if err != nil {
		return fmt.Errorf("updating pr status: %w", err)
	}
	return nil
}
