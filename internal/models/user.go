package models

import(
	"time"
)

type User struct {
	ID	int
	Name	string
	Email   string
	Password string
	Role 	string
	Status 	string
	CreatedAt time.Time
	UpdatedAt time.Time
}

