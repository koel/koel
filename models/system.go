package models

import (
	"context"
	"crypto/rand"
	"encoding/json/jsontext"
	"slices"
	"time"

	"go.laravel.com/str"

	"app/enums"
	"app/values"
)

type Organization struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Slug      *string    `json:"slug"`
	OwnerID   *int64     `json:"owner_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func (organization *Organization) Creating(context.Context) error {
	ensureULID(&organization.ID)

	return nil
}

// Setting is a Koel setting. OrganizationID is nil for install-wide settings.
type Setting struct {
	ID             int64                          `json:"id"`
	OrganizationID *string                        `json:"organization_id"`
	Key            string                         `json:"key"`
	Value          values.Lenient[jsontext.Value] `json:"value"`
}

// License is a Koel Plus license. The key is encrypted as PHP's EncryptedValueCast encrypts it.
type License struct {
	ID              int64                                   `json:"id"`
	Key             string                                  `json:"-"`
	Hash            *string                                 `json:"-"`
	Instance        *values.Lenient[values.LicenseInstance] `json:"instance"`
	Meta            *values.Lenient[values.LicenseMeta]     `json:"meta"`
	ExpiresAt       *time.Time                              `json:"expires_at"`
	CreatedAt       *time.Time                              `json:"created_at"`
	UpdatedAt       *time.Time                              `json:"updated_at"`
	LastValidatedAt *time.Time                              `json:"last_validated_at"`
}

// Passkey is the laravel/passkeys model.
type Passkey struct {
	ID           int64                                   `json:"id"`
	UserID       int64                                   `json:"user_id"`
	Name         string                                  `json:"name"`
	CredentialID string                                  `json:"credential_id"`
	Credential   values.Lenient[values.CredentialRecord] `json:"-"`
	LastUsedAt   *time.Time                              `json:"last_used_at"`
	CreatedAt    *time.Time                              `json:"created_at"`
	UpdatedAt    *time.Time                              `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// Tokenable is what owns a personal access token: a *User.
type Tokenable interface{ tokenable() }

// PersonalAccessToken is a Laravel Sanctum token, so tokens PHP Koel issued keep working and the other way round.
type PersonalAccessToken struct {
	ID            int64                     `json:"id"`
	TokenableType string                    `json:"tokenable_type"`
	TokenableID   int64                     `json:"tokenable_id"`
	Name          string                    `json:"name"`
	Token         string                    `json:"-"`
	Abilities     *values.Lenient[[]string] `json:"abilities"`
	LastUsedAt    *time.Time                `json:"last_used_at"`
	ExpiresAt     *time.Time                `json:"expires_at"`
	CreatedAt     *time.Time                `json:"created_at"`
	UpdatedAt     *time.Time                `json:"updated_at"`

	Tokenable Tokenable `json:"tokenable,omitzero" model:"morph_to"`
}

func (token PersonalAccessToken) Can(ability string) bool {
	if token.Abilities == nil {
		return false
	}

	return slices.Contains(token.Abilities.V, "*") || slices.Contains(token.Abilities.V, ability)
}

func (token PersonalAccessToken) IsExpired(now time.Time) bool {
	return token.ExpiresAt != nil && !token.ExpiresAt.After(now)
}

// BroadcastEvent is an event for the browsers listening over server-sent events: one user's, one organization's, or
// everyone's when both UserID and OrganizationID are nil. Sender is the browser that sent a remote-control command,
// which doesn't hear its own command back.
type BroadcastEvent struct {
	ID             int64     `json:"id"`
	UserID         *int64    `json:"user_id"`
	OrganizationID *string   `json:"organization_id"`
	Name           string    `json:"name"`
	Payload        string    `json:"payload"`
	Sender         *string   `json:"sender"`
	CreatedAt      time.Time `json:"created_at"`
}

func (event BroadcastEvent) IsForUser(user User) bool {
	return (event.UserID == nil || *event.UserID == user.ID) &&
		(event.OrganizationID == nil || *event.OrganizationID == user.OrganizationID)
}

func (event BroadcastEvent) IsForBrowser(user User, browser string) bool {
	return event.IsForUser(user) && (event.Sender == nil || *event.Sender != browser)
}

// AgentConversation is a conversation with the AI assistant, stored as laravel/ai stores it.
type AgentConversation struct {
	ID        string     `json:"id" db:",uuid"`
	UserID    *int64     `json:"user_id"`
	Title     string     `json:"title"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// AgentConversationMessage is one turn of a conversation with the AI assistant. Its lists are JSON text, as
// laravel/ai writes them.
type AgentConversationMessage struct {
	ID             string     `json:"id" db:",uuid"`
	ConversationID string     `json:"conversation_id"`
	UserID         *int64     `json:"user_id"`
	Agent          string     `json:"agent"`
	Role           string     `json:"role"`
	Content        string     `json:"content"`
	Attachments    string     `json:"attachments"`
	ToolCalls      string     `json:"tool_calls"`
	ToolResults    string     `json:"tool_results"`
	Usage          string     `json:"usage"`
	Meta           string     `json:"meta"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`

	Conversation *AgentConversation `json:"conversation,omitzero" model:"belongs_to,foreign_key=conversation_id"`
}

// Embed is a player for something of a user's, to put on another site.
type Embed struct {
	ID             string               `json:"id"`
	UserID         int64                `json:"user_id"`
	EmbeddableID   *string              `json:"embeddable_id"`
	EmbeddableType enums.EmbeddableType `json:"embeddable_type"`
	CreatedAt      *time.Time           `json:"created_at"`
	UpdatedAt      *time.Time           `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (embed *Embed) Creating(context.Context) error {
	ensureULID(&embed.ID)

	return nil
}

// Theme is a custom look a Koel Plus user made.
type Theme struct {
	ID         string                                 `json:"id"`
	UserID     int64                                  `json:"user_id"`
	Name       string                                 `json:"name"`
	Thumbnail  *string                                `json:"thumbnail"`
	Properties values.Lenient[values.ThemeProperties] `json:"properties"`
	CreatedAt  *time.Time                             `json:"created_at"`
	UpdatedAt  *time.Time                             `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (theme *Theme) Creating(context.Context) error {
	ensureULID(&theme.ID)

	return nil
}

type RadioStation struct {
	ID          string     `json:"id"`
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	URL         string     `json:"url" db:"url"`
	Logo        *string    `json:"logo"`
	Description *string    `json:"description"`
	HomepageURL *string    `json:"homepage_url" db:"homepage_url"`
	IsPublic    bool       `json:"is_public" db:",default"`
	CreatedAt   *time.Time `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Favorites []Favorite `json:"favorites,omitzero" model:"morph_many,name=favoriteable"`
	Tags      []Tag      `json:"tags,omitzero" model:"belongs_to_many"`
}

func (RadioStation) MorphName() string { return "radio-station" }

func (*RadioStation) favoriteable() {}

func (station *RadioStation) Creating(context.Context) error {
	ensureULID(&station.ID)

	return nil
}

// IsFavorite reports whether the user whose favorites were loaded marked the station.
func (station RadioStation) IsFavorite() bool {
	return len(station.Favorites) > 0
}

const ListeningSessionIdleTime = 30 * time.Minute

// ListeningSession is a queue and a playback clock its members share. The position is an anchor: where playback was
// at a moment of the server's clock, so each member works out where it is now.
type ListeningSession struct {
	ID             int64      `json:"id"`
	Token          string     `json:"token"`
	Code           string     `json:"code"`
	HostID         int64      `json:"host_id"`
	CurrentSongID  *string    `json:"current_song_id"`
	AnchorPosition float64    `json:"anchor_position" db:",default"`
	AnchoredAtMs   int64      `json:"anchored_at_ms" db:"anchored_at_ms"`
	IsPlaying      bool       `json:"is_playing" db:",default"`
	Version        int64      `json:"version" db:",default"`
	ActiveAt       time.Time  `json:"active_at"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`

	Host    *User                  `json:"host,omitzero" model:"belongs_to,foreign_key=host_id"`
	Members []User                 `json:"members,omitzero" model:"belongs_to_many,table=listening_session_user"`
	Songs   []ListeningSessionSong `json:"songs,omitzero" model:"has_many"`
}

func (session *ListeningSession) Creating(context.Context) error {
	if session.Token == "" {
		session.Token = str.UUID()
	}

	if session.Code == "" {
		session.Code = NewListeningSessionCode()
	}

	return nil
}

const (
	ListeningSessionCodeLength = 6
	listeningSessionCodeChars  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

// NewListeningSessionCode is a code people can read out and type, so it leaves out letters and digits that look alike.
func NewListeningSessionCode() string {
	code := make([]byte, ListeningSessionCodeLength)
	rand.Read(code)

	for i, b := range code {
		code[i] = listeningSessionCodeChars[int(b)%len(listeningSessionCodeChars)]
	}

	return string(code)
}

// IsIdle reports whether nobody has played anything for half an hour.
func (session ListeningSession) IsIdle(now time.Time) bool {
	return !session.ActiveAt.After(now.Add(-ListeningSessionIdleTime))
}

func (session ListeningSession) HasMember(user User) bool {
	return slices.ContainsFunc(session.Members, func(member User) bool { return member.ID == user.ID })
}

func (session ListeningSession) IsCurrentSong(songID string) bool {
	return session.CurrentSongID != nil && *session.CurrentSongID == songID
}

// PositionAt is the second of the current song the session has reached. A clock that runs behind the one the anchor
// was set by doesn't take it back.
func (session ListeningSession) PositionAt(now time.Time) float64 {
	if !session.IsPlaying {
		return session.AnchorPosition
	}

	return session.AnchorPosition + float64(max(now.UnixMilli()-session.AnchoredAtMs, 0))/1000
}

// ListeningSessionSong is a song's place in a session's queue.
type ListeningSessionSong struct {
	ID                 int64  `json:"id"`
	ListeningSessionID int64  `json:"listening_session_id"`
	SongID             string `json:"song_id"`
	Position           int64  `json:"position"`

	ListeningSession *ListeningSession `json:"listening_session,omitzero" model:"belongs_to"`
}
