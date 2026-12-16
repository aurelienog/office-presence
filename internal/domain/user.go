package domain

import "time"

// User represents a registered user in the office presence system.
type User struct {
	ID           string
	Username     string
	Email        string
	DisplayName  string
	RegisteredAt time.Time
	UpdatedAt    time.Time
}
