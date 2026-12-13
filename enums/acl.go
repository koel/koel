package enums

import (
	"errors"
	"slices"
)

// Role is a user's role. Community installs offer only RoleAdmin and RoleUser.
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleManager Role = "manager"
	RoleUser    Role = "user"
	RoleGuest   Role = "guest"
)

var allRoles = []Role{RoleAdmin, RoleManager, RoleUser, RoleGuest}

func ParseRole(name string) (Role, error) {
	if role := Role(name); slices.Contains(allRoles, role) {
		return role, nil
	}

	return "", errors.New("isn't a role: use admin, manager, user or guest")
}

func AvailableRoles(isPlus bool) []Role {
	var roles []Role
	for _, role := range allRoles {
		if role.IsAvailable(isPlus) {
			roles = append(roles, role)
		}
	}

	return roles
}

func (role Role) Label() string {
	switch role {
	case RoleAdmin:
		return "Admin"
	case RoleManager:
		return "Manager"
	case RoleGuest:
		return "Guest"
	default:
		return "User"
	}
}

func (role Role) Level() int {
	switch role {
	case RoleAdmin:
		return 3
	case RoleManager:
		return 2
	case RoleUser:
		return 1
	default:
		return 0
	}
}

func (role Role) CanManage(other Role) bool {
	return role.Level() >= other.Level()
}

func (role Role) IsDefault() bool {
	return role == RoleUser
}

// IsAvailable reports whether the role can be given: managers and guests need Koel Plus.
func (role Role) IsAvailable(isPlus bool) bool {
	return isPlus || role == RoleAdmin || role == RoleUser
}

func (role Role) Description(isPlus bool) string {
	switch {
	case role == RoleAdmin:
		return "Admins can manage everything."
	case role == RoleManager && isPlus:
		return "Managers can manage users and perform other management tasks."
	case role == RoleManager:
		return "Managers can manage users, upload musics, and perform other management tasks."
	case role == RoleUser && isPlus:
		return "Users can upload and manage their own music."
	case role == RoleUser:
		return "Users can play music and manage their own playlists."
	default:
		return "Guests can only play music shared by others; they cannot upload or manage their own library."
	}
}

// Assignable lists the roles the role may give, lowest first.
func (role Role) Assignable(isPlus bool) []Role {
	var roles []Role
	for _, other := range slices.Backward(allRoles) {
		if other.IsAvailable(isPlus) && role.CanManage(other) {
			roles = append(roles, other)
		}
	}

	return roles
}

type Permission string

const (
	ManageSettings      Permission = "manage settings"
	ManageUsers         Permission = "manage users"
	ManageSongs         Permission = "manage songs"
	ManageRadioStations Permission = "manage radio stations"
	ManagePodcasts      Permission = "manage podcasts"
)
