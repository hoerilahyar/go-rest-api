package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"go-rest-api/internal/models"
)

type UserRepository interface {
	Create(user *models.User) error
	FindByEmail(email string) (*models.User, error)
	FindByID(id uint) (*models.User, error)
	FindAll() ([]models.User, error)
	Update(user *models.User) error
	Delete(id uint) error
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *models.User) error {
	query := "INSERT INTO users (username, email, password, role_id) VALUES (?, ?, ?, ?)"
	result, err := r.db.Exec(query, user.Username, user.Email, user.Password, user.RoleID)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = uint(id)
	return nil
}

func (r *userRepository) FindByEmail(email string) (*models.User, error) {
	query := `
        SELECT u.id, u.username, u.email, u.password, u.role_id, u.created_at, u.updated_at,
               r.id, r.name, r.permissions, r.created_at, r.updated_at
        FROM users u
        INNER JOIN roles r ON u.role_id = r.id
        WHERE u.email = ?`

	var user models.User
	var role models.Role
	var permissionsJSON []byte

	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.Password, &user.RoleID,
		&user.CreatedAt, &user.UpdatedAt,
		&role.ID, &role.Name, &permissionsJSON, &role.CreatedAt, &role.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	// Parse permissions JSON
	if err := json.Unmarshal(permissionsJSON, &role.Permissions); err != nil {
		return nil, err
	}

	user.Role = &role
	return &user, nil
}

func (r *userRepository) FindByID(id uint) (*models.User, error) {
	query := `
        SELECT u.id, u.username, u.email, u.password, u.role_id, u.created_at, u.updated_at,
               r.id, r.name, r.permissions, r.created_at, r.updated_at
        FROM users u
        INNER JOIN roles r ON u.role_id = r.id
        WHERE u.id = ?`

	var user models.User
	var role models.Role
	var permissionsJSON []byte

	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Username, &user.Email, &user.Password, &user.RoleID,
		&user.CreatedAt, &user.UpdatedAt,
		&role.ID, &role.Name, &permissionsJSON, &role.CreatedAt, &role.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	// Parse permissions JSON
	if err := json.Unmarshal(permissionsJSON, &role.Permissions); err != nil {
		return nil, err
	}

	user.Role = &role
	return &user, nil
}

func (r *userRepository) FindAll() ([]models.User, error) {
	query := `
        SELECT u.id, u.username, u.email, u.password, u.role_id, u.created_at, u.updated_at,
               r.id, r.name, r.permissions, r.created_at, r.updated_at
        FROM users u
        INNER JOIN roles r ON u.role_id = r.id`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		var role models.Role
		var permissionsJSON []byte

		err := rows.Scan(
			&user.ID, &user.Username, &user.Email, &user.Password, &user.RoleID,
			&user.CreatedAt, &user.UpdatedAt,
			&role.ID, &role.Name, &permissionsJSON, &role.CreatedAt, &role.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Parse permissions JSON
		if err := json.Unmarshal(permissionsJSON, &role.Permissions); err != nil {
			return nil, err
		}

		user.Role = &role
		users = append(users, user)
	}

	return users, nil
}

func (r *userRepository) Update(user *models.User) error {
	query := "UPDATE users SET username = ?, email = ?, role_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?"
	_, err := r.db.Exec(query, user.Username, user.Email, user.RoleID, user.ID)
	return err
}

func (r *userRepository) Delete(id uint) error {
	query := "DELETE FROM users WHERE id = ?"
	_, err := r.db.Exec(query, id)
	return err
}
