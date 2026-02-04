package feature

import (
	"fmt"
	"time"
)

// AddNote adds a new note to a feature.
func (db *DB) AddNote(note *Note) error {
	if note.Category == "" {
		note.Category = NoteCategoryContext
	}

	result, err := db.conn.Exec(`
		INSERT INTO notes (feature_id, content, category, created_at, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`, note.FeatureID, note.Content, note.Category)
	if err != nil {
		return fmt.Errorf("inserting note: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("getting note ID: %w", err)
	}
	note.ID = id
	note.CreatedAt = time.Now()
	note.UpdatedAt = time.Now()

	return nil
}

// ListNotes returns all notes for a feature.
func (db *DB) ListNotes(featureID int64) ([]Note, error) {
	rows, err := db.conn.Query(`
		SELECT id, feature_id, content, category, linear_comment_id, created_at, updated_at
		FROM notes
		WHERE feature_id = ?
		ORDER BY created_at ASC
	`, featureID)
	if err != nil {
		return nil, fmt.Errorf("querying notes: %w", err)
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.FeatureID, &n.Content, &n.Category, &n.LinearCommentID, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning note: %w", err)
		}
		notes = append(notes, n)
	}

	return notes, rows.Err()
}

// GetNote returns a note by ID.
func (db *DB) GetNote(id int64) (*Note, error) {
	var n Note
	err := db.conn.QueryRow(`
		SELECT id, feature_id, content, category, linear_comment_id, created_at, updated_at
		FROM notes
		WHERE id = ?
	`, id).Scan(&n.ID, &n.FeatureID, &n.Content, &n.Category, &n.LinearCommentID, &n.CreatedAt, &n.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("querying note: %w", err)
	}
	return &n, nil
}

// DeleteNote deletes a note by ID.
func (db *DB) DeleteNote(id int64) error {
	result, err := db.conn.Exec(`DELETE FROM notes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("deleting note: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("note not found")
	}

	return nil
}

// SetLinearCommentID sets the Linear comment ID for a note.
func (db *DB) SetLinearCommentID(noteID int64, commentID string) error {
	_, err := db.conn.Exec(`
		UPDATE notes
		SET linear_comment_id = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, commentID, noteID)
	if err != nil {
		return fmt.Errorf("updating note linear_comment_id: %w", err)
	}
	return nil
}

// ListUnsyncedNotes returns notes that haven't been synced to Linear.
func (db *DB) ListUnsyncedNotes(featureID int64) ([]Note, error) {
	rows, err := db.conn.Query(`
		SELECT id, feature_id, content, category, linear_comment_id, created_at, updated_at
		FROM notes
		WHERE feature_id = ? AND linear_comment_id = ''
		ORDER BY created_at ASC
	`, featureID)
	if err != nil {
		return nil, fmt.Errorf("querying unsynced notes: %w", err)
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.FeatureID, &n.Content, &n.Category, &n.LinearCommentID, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning note: %w", err)
		}
		notes = append(notes, n)
	}

	return notes, rows.Err()
}
