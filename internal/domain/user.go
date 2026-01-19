package domain

import "time"

// Role represents user authorization level
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// User represents a system user (domain model)
type User struct {
	ID        string
	Name      string
	Email     string
	Role      Role
	TeamID    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
