package domain

import "time"

// Team represents a group of users collaborating together
type Team struct {
	ID        string
	Name      string
	OwnerID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}
