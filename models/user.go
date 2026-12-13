package models

import (
	"context"
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/str"

	"app/values"
)

type User struct {
	ID                     int64                                      `json:"id"`
	Name                   string                                     `json:"name"`
	Email                  string                                     `json:"email"`
	Password               *string                                    `json:"-"`
	RememberToken          *string                                    `json:"-"`
	PublicID               *string                                    `json:"public_id"`
	OrganizationID         string                                     `json:"organization_id"`
	AvatarFile             *string                                    `json:"avatar" db:"avatar"`
	StoredPreferences      *values.Lenient[map[string]jsontext.Value] `json:"-" db:"preferences"`
	InvitationToken        *string                                    `json:"-"`
	InvitedAt              *time.Time                                 `json:"-"`
	InvitationAcceptedAt   *time.Time                                 `json:"-"`
	InvitedByID            *int64                                     `json:"-"`
	SSOProvider            *string                                    `json:"sso_provider" db:"sso_provider"`
	SSOID                  *string                                    `json:"sso_id" db:"sso_id"`
	SubsonicAPIKey         *crypt.Encrypted[string]                   `json:"-" db:"subsonic_api_key"`
	SubsonicAPIKeyHash     *string                                    `json:"-" db:"subsonic_api_key_hash"`
	TwoFactorSecret        *crypt.Encrypted[string]                   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string]                 `json:"-"`
	TwoFactorConfirmedAt   *time.Time                                 `json:"-"`
	DeletionRequestedAt    *time.Time                                 `json:"-"`
	CreatedAt              *time.Time                                 `json:"created_at"`
	UpdatedAt              *time.Time                                 `json:"updated_at"`

	Organization    *Organization         `json:"organization,omitzero" model:"belongs_to"`
	OwnedPlaylists  []MemberPlaylist      `json:"owned_playlists,omitzero" model:"belongs_to_many,scope=OwnedByMember"`
	Playlists       []MemberPlaylist      `json:"playlists,omitzero" model:"belongs_to_many"`
	PlaylistFolders []PlaylistFolder      `json:"playlist_folders,omitzero" model:"has_many"`
	Tokens          []PersonalAccessToken `json:"tokens,omitzero" model:"morph_many,name=tokenable"`
}

func (User) MorphName() string { return `App\Models\User` }

func (*User) tokenable() {}

func (user *User) Creating(context.Context) error {
	if user.PublicID == nil {
		user.PublicID = new(str.UUID())
	}

	return nil
}

func (user User) IsProspect() bool {
	return user.InvitationToken != nil && *user.InvitationToken != ""
}

func (user User) HasTwoFactorEnabled() bool {
	return user.TwoFactorConfirmedAt != nil
}

func (user User) IsPendingDeletion() bool {
	return user.DeletionRequestedAt != nil
}
