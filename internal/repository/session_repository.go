package repository

import (
	"database/sql"
	"time"
)

type SessionRepository struct {
	DB *sql.DB
}

func (r *SessionRepository) CreateSession(userID int, token string) error {
	query := `
	INSERT INTO user_sessions (user_id, token, expires_at)
	VALUES ($1, $2, $3)`

	expiresAt := time.Now().Add(24 * time.Hour)

	_, err := r.DB.Exec(query, userID, token, expiresAt)
	return err
}