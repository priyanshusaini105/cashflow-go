package store

import (
	"database/sql"
	"log"

	"cashflow-go/internal/app/models"

	_ "github.com/mattn/go-sqlite3"
)

// Store defines the interface for data persistence
type Store interface {
	GetUser(id int) *models.User
	Close() error
}

// SQLStore is an implementation of Store using SQLite
type SQLStore struct {
	*sql.DB
}

// NewSQLStore creates and returns a new SQLStore instance
func NewSQLStore(dbPath string) (*SQLStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	store := &SQLStore{db}
	return store, nil
}

// GetUser queries the database for a user and returns it if found, nil otherwise
func (s *SQLStore) GetUser(id int) *models.User {
	var user *models.User

	rows, err := s.Query("SELECT user_id, first_name, last_name, email FROM users WHERE user_id = ?", id)
	if err != nil {
		log.Printf("Error querying user: %v", err)
		return nil
	}
	defer rows.Close()

	var (
		userID    int64
		firstName string
		lastName  string
		email     string
	)

	for rows.Next() {
		if err = rows.Scan(&userID, &firstName, &lastName, &email); err != nil {
			log.Printf("Error scanning user row: %v", err)
			return nil
		}
		user = &models.User{userID, firstName, lastName, email}
	}

	return user
}

// Close closes the database connection
func (s *SQLStore) Close() error {
	return s.DB.Close()
}
// Enhanced store operations
// Enhanced store operations
// Database operations
// Database operations
