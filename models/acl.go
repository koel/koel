package models

import "time"

// Role is a spatie/laravel-permission role. Koel gives each user one.
type Role struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	GuardName string     `json:"guard_name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	Permissions []Permission `json:"permissions,omitzero" model:"belongs_to_many,table=role_has_permissions"`
}

// Permission is a spatie/laravel-permission permission, granted through a role or to a user directly.
type Permission struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	GuardName string     `json:"guard_name"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
