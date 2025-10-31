package database

import (
	"database/sql"
	"fmt"
	"go-rest-api/internal/config"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func InitDB(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create tables if not exist
	if err := createTables(db); err != nil {
		return nil, err
	}

	// Create default roles
	if err := CreateDefaultRoles(db); err != nil {
		return nil, err
	}

	log.Println("Connected to MySQL database successfully")
	return db, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS roles (
            id INT AUTO_INCREMENT PRIMARY KEY,
            name VARCHAR(50) NOT NULL UNIQUE,
            permissions JSON,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
        )`,

		`CREATE TABLE IF NOT EXISTS users (
            id INT AUTO_INCREMENT PRIMARY KEY,
            username VARCHAR(100) NOT NULL UNIQUE,
            email VARCHAR(255) NOT NULL UNIQUE,
            password VARCHAR(255) NOT NULL,
            role_id INT NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            FOREIGN KEY (role_id) REFERENCES roles(id)
        )`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return fmt.Errorf("error creating table: %v", err)
		}
	}

	return nil
}

func CreateDefaultRoles(db *sql.DB) error {
	defaultRoles := map[string]string{
		"admin": `["users:read", "users:write", "users:delete", "profile:read", "profile:write"]`,
		"user":  `["profile:read", "profile:write"]`,
	}

	for name, permissions := range defaultRoles {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM roles WHERE name = ?", name).Scan(&count)
		if err != nil {
			return err
		}

		if count == 0 {
			_, err = db.Exec("INSERT INTO roles (name, permissions) VALUES (?, ?)", name, permissions)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
