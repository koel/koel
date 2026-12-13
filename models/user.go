package models

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/mail"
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
	Roles           []Role                `json:"roles,omitzero" model:"morph_to_many,name=model,table=model_has_roles,related_column=role_id"`
	Permissions     []Permission          `json:"permissions,omitzero" model:"morph_to_many,name=model,table=model_has_permissions,related_column=permission_id"`
	Passkeys        []Passkey             `json:"passkeys,omitzero" model:"has_many"`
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

func (user User) AuthIdentifier() string {
	return strconv.FormatInt(user.ID, 10)
}

func (user User) AuthPassword() string {
	if user.Password == nil {
		return ""
	}

	return *user.Password
}

func (user User) AuthRememberToken() string {
	if user.RememberToken == nil {
		return ""
	}

	return *user.RememberToken
}

func (user User) MailAddress() mail.Address {
	return mail.Address{Name: user.Name, Email: user.Email}
}

func (user User) HasPassword() bool {
	return user.AuthPassword() != ""
}

// IncludesPublicMedia reports whether the user's preferences show others' public songs, as they do unless turned off.
func (user User) IncludesPublicMedia() bool {
	if user.StoredPreferences == nil {
		return true
	}

	stored, ok := user.StoredPreferences.V["include_public_media"]
	if !ok {
		return true
	}

	var value any
	if json.Unmarshal(stored, &value) != nil {
		return true
	}

	switch value := value.(type) {
	case bool:
		return value
	case float64:
		return value != 0
	case string:
		parsed, err := strconv.ParseBool(value)

		return err != nil || parsed
	default:
		return true
	}
}

var transcodeQualities = []int{64, 96, 128, 192, 256, 320}

const fallbackTranscodeQuality = 128

// TranscodeQuality is the bit rate the user picked for transcodes, the default when they haven't picked one, or 128
// for a pick Koel doesn't offer.
func (user User) TranscodeQuality(defaultQuality int) int {
	if user.StoredPreferences == nil {
		return defaultQuality
	}

	stored, ok := user.StoredPreferences.V["transcode_quality"]
	if !ok {
		return defaultQuality
	}

	var value any
	if json.Unmarshal(stored, &value) != nil || value == nil {
		return defaultQuality
	}

	var quality int
	switch value := value.(type) {
	case float64:
		quality = int(value)
	case string:
		parsed, _ := strconv.ParseFloat(strings.TrimSpace(value), 64)
		quality = int(parsed)
	}

	if !slices.Contains(transcodeQualities, quality) {
		return fallbackTranscodeQuality
	}

	return quality
}
