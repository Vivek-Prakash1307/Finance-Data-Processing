package repository

import (
	"database/sql"
	"github.com/Vivek-Prakash1307/finance/internal/models"
)

type UserRepository struct {
	DB *sql.DB
}

func (r *UserRepository) CreateUser(user models.User) error {
	query := `
	INSERT INTO users (name, email, password, role)
	VALUES ($1, $2, $3, $4)`

	_, err := r.DB.Exec(query, user.Name, user.Email, user.Password, user.Role)
	return err
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	query := `
	SELECT id, name, email, password, role
	FROM users WHERE email = $1`

	row := r.DB.QueryRow(query, email)

	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Role)

	if err != nil {
		return nil, err
	}

	return &user, nil
}