package services

import (
	"database/sql"
	"fmt"
	"strings"
)

type UserService struct {
	db *sql.DB
}

type User struct {
	ID        int64
	Name      string
	Email     string
	Telephone string
	Direction string
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (u *UserService) GetUsers() ([]User, error) {
	rows, err := u.db.Query(`
		SELECT id, COALESCE(name, ''), COALESCE(email, ''),
			COALESCE(telephone, ''), COALESCE(direction, '')
		FROM User ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Telephone, &user.Direction); err != nil {
			return nil, fmt.Errorf("read users: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read users: %w", err)
	}

	return users, nil
}

func (u *UserService) CreateUser(name, email, telephone, direction string) (User, error) {
	user := User{
		Name:      strings.TrimSpace(name),
		Email:     strings.TrimSpace(email),
		Telephone: strings.TrimSpace(telephone),
		Direction: strings.TrimSpace(direction),
	}
	if user.Name == "" || user.Email == "" || user.Telephone == "" || user.Direction == "" {
		return User{}, fmt.Errorf("all customer fields are required")
	}

	result, err := u.db.Exec(
		`INSERT INTO User (name, email, telephone, direction) VALUES (?, ?, ?, ?)`,
		user.Name, user.Email, user.Telephone, user.Direction,
	)
	if err != nil {
		return User{}, fmt.Errorf("create user: %w", err)
	}
	user.ID, err = result.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("get created user ID: %w", err)
	}

	return user, nil
}
