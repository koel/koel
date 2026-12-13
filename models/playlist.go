package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/enums"
	"app/values"
)

// PlaylistMembership is a row of playlist_user: what a user is to a playlist.
type PlaylistMembership struct {
	Role enums.PlaylistRole `json:"role"`
}

// PlaylistMember is one of a playlist's users, with their row of playlist_user.
type PlaylistMember struct {
	User
	Membership PlaylistMembership `json:"membership" model:"join"`
}

// MemberPlaylist is one of a user's playlists, with their row of playlist_user.
type MemberPlaylist struct {
	Playlist
	Membership PlaylistMembership `json:"membership" model:"join"`
}

type Playlist struct {
	ID             string                        `json:"id" db:",uuid"`
	Name           string                        `json:"name"`
	Description    string                        `json:"description"`
	StoredRules    *string                       `json:"-" db:"rules"`
	Cover          *string                       `json:"cover"`
	SmartLimit     *int64                        `json:"smart_limit"`
	SmartLimitUnit *enums.SmartPlaylistLimitUnit `json:"smart_limit_unit"`
	SmartOrder     *enums.SmartPlaylistOrder     `json:"smart_order"`
	CreatedAt      *time.Time                    `json:"created_at"`
	UpdatedAt      *time.Time                    `json:"updated_at"`

	Owners        []PlaylistMember `json:"owners,omitzero" model:"belongs_to_many,scope=PlaylistOwner"`
	Users         []PlaylistMember `json:"users,omitzero" model:"belongs_to_many"`
	Collaborators []PlaylistMember `json:"collaborators,omitzero" model:"belongs_to_many,scope=PlaylistCollaborator"`
	Folders       []PlaylistFolder `json:"folders,omitzero" model:"belongs_to_many,table=playlist_playlist_folder,related_column=folder_id"`
	Entries       []PlaylistEntry  `json:"entries,omitzero" model:"has_many"`
}

func (Playlist) OwnedByMember(q *model.Builder[Playlist]) *model.Builder[Playlist] {
	return q.WhereEq("playlist_user.role", enums.PlaylistOwner)
}

func (User) PlaylistOwner(q *model.Builder[User]) *model.Builder[User] {
	return q.WhereEq("playlist_user.role", enums.PlaylistOwner)
}

func (User) PlaylistCollaborator(q *model.Builder[User]) *model.Builder[User] {
	return q.WhereEq("playlist_user.role", enums.PlaylistCollaborator)
}

// RuleGroups are the smart playlist's rule groups, or false when they can't be read.
func (playlist Playlist) RuleGroups() ([]values.SmartPlaylistRuleGroup, bool) {
	if playlist.StoredRules == nil {
		return nil, false
	}

	return values.ParseSmartPlaylistRuleGroups([]byte(*playlist.StoredRules))
}

// SmartPlaylistLimit is the playlist's limit, when it has both a value and a unit.
func (playlist Playlist) SmartPlaylistLimit() (values.SmartPlaylistLimit, bool) {
	if playlist.SmartLimit == nil || playlist.SmartLimitUnit == nil || *playlist.SmartLimit <= 0 {
		return values.SmartPlaylistLimit{}, false
	}

	return values.SmartPlaylistLimit{Value: *playlist.SmartLimit, Unit: *playlist.SmartLimitUnit}, true
}

func (playlist Playlist) IsSmart() bool {
	groups, ok := playlist.RuleGroups()

	return ok && len(groups) > 0
}

// IsCollaborative needs the collaborators loaded on Koel Plus.
func (playlist Playlist) IsCollaborative(isPlus bool) bool {
	return isPlus && !playlist.IsSmart() && len(playlist.Collaborators) > 0
}

func (playlist Playlist) HasCollaborator(user User) bool {
	return slices.ContainsFunc(playlist.Collaborators, func(collaborator PlaylistMember) bool { return collaborator.ID == user.ID })
}

func (playlist Playlist) Owner() (User, bool) {
	if len(playlist.Owners) == 0 {
		return User{}, false
	}

	return playlist.Owners[0].User, true
}

// Members are the owner and the collaborators.
func (playlist Playlist) Members() []PlaylistMember {
	return slices.Concat(playlist.Owners, playlist.Collaborators)
}

func (playlist Playlist) OwnedBy(user User) bool {
	return slices.ContainsFunc(playlist.Owners, func(owner PlaylistMember) bool { return owner.ID == user.ID })
}

// FolderOf is the folder the user filed the playlist in.
func (playlist Playlist) FolderOf(user User) (PlaylistFolder, bool) {
	index := slices.IndexFunc(playlist.Folders, func(folder PlaylistFolder) bool { return folder.UserID == user.ID })
	if index < 0 {
		return PlaylistFolder{}, false
	}

	return playlist.Folders[index], true
}

type PlaylistFolder struct {
	ID        string     `json:"id" db:",uuid"`
	Name      string     `json:"name"`
	ParentID  *string    `json:"parent_id"`
	UserID    int64      `json:"user_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	User      *User      `json:"user,omitzero" model:"belongs_to"`
	Playlists []Playlist `json:"playlists,omitzero" model:"belongs_to_many,table=playlist_playlist_folder,parent_column=folder_id"`
}

func (folder PlaylistFolder) OwnedBy(user User) bool {
	return folder.UserID == user.ID
}

// PlaylistEntry is a song's place in a standard playlist, with the collaborator who added it.
type PlaylistEntry struct {
	ID         int64      `json:"id"`
	PlaylistID string     `json:"playlist_id"`
	SongID     string     `json:"song_id"`
	UserID     int64      `json:"user_id"`
	Position   int64      `json:"position" db:",default"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	Playlist *Playlist `json:"playlist,omitzero" model:"belongs_to"`
	Song     *Song     `json:"song,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}

func (PlaylistEntry) TableName() string { return "playlist_song" }

// PlaylistCollaborationToken is an invitation to collaborate on a playlist, shared as a link.
type PlaylistCollaborationToken struct {
	ID         int64      `json:"id"`
	PlaylistID string     `json:"playlist_id"`
	Token      string     `json:"token"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	Playlist *Playlist `json:"playlist,omitzero" model:"belongs_to"`
}

const collaborationTokenLifetime = 7 * 24 * time.Hour

func (token *PlaylistCollaborationToken) Creating(context.Context) error {
	if token.Token == "" {
		token.Token = str.UUID()
	}

	return nil
}

func (token PlaylistCollaborationToken) IsExpired(now time.Time) bool {
	return token.CreatedAt == nil || !token.CreatedAt.Add(collaborationTokenLifetime).After(now)
}

// PlaylistRadio is a playlist, or the favorites of the user in UserID, broadcast as a radio station.
type PlaylistRadio struct {
	ID         int64      `json:"id"`
	PlaylistID *string    `json:"playlist_id"`
	UserID     *int64     `json:"user_id"`
	Token      string     `json:"token"`
	StartedAt  time.Time  `json:"started_at"`
	CreatedAt  *time.Time `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at"`

	Playlist *Playlist `json:"playlist,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}
