package resources

import (
	"app/enums"
	"app/models"
	"app/values"
)

type PlaylistResource struct {
	Type            string                           `json:"type"`
	ID              string                           `json:"id"`
	Name            string                           `json:"name"`
	Description     string                           `json:"description"`
	FolderID        *string                          `json:"folder_id"`
	UserID          *string                          `json:"user_id"`
	OwnerID         *string                          `json:"owner_id"`
	IsSmart         bool                             `json:"is_smart"`
	IsCollaborative bool                             `json:"is_collaborative"`
	Rules           *[]values.SmartPlaylistRuleGroup `json:"rules"`
	Limit           *values.SmartPlaylistLimit       `json:"limit"`
	Order           *enums.SmartPlaylistOrder        `json:"order"`
	Cover           *string                          `json:"cover"`
	CreatedAt       *string                          `json:"created_at"`
	Permissions     Permissions                      `json:"permissions"`
}

// Playlist needs a playlist a repository loaded for the viewer.
func Playlist(playlist models.Playlist, view View) PlaylistResource {
	isOwner := playlist.OwnedBy(view.Viewer.User)

	resource := PlaylistResource{
		Type:            "playlists",
		ID:              playlist.ID,
		Name:            playlist.Name,
		Description:     playlist.Description,
		IsSmart:         playlist.IsSmart(),
		IsCollaborative: playlist.IsCollaborative(view.Viewer.IsPlus),
		Order:           playlist.SmartOrder,
		Cover:           view.imageURL(playlist.Cover),
		CreatedAt:       formatDate(playlist.CreatedAt),
		Permissions:     Permissions{Edit: isOwner, Delete: isOwner},
	}

	if folder, ok := playlist.FolderOf(view.Viewer.User); ok {
		resource.FolderID = &folder.ID
	}

	if owner, ok := playlist.Owner(); ok {
		resource.UserID = owner.PublicID
		resource.OwnerID = owner.PublicID
	}

	if groups, ok := playlist.RuleGroups(); ok {
		resource.Rules = &groups
	}

	if limit, ok := playlist.SmartPlaylistLimit(); ok {
		resource.Limit = &limit
	}

	return resource
}

func Playlists(playlists []models.Playlist, view View) []PlaylistResource {
	return mapTo(playlists, func(playlist models.Playlist) PlaylistResource { return Playlist(playlist, view) })
}

type PlaylistFolderResource struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	ParentID  *string `json:"parent_id"`
	UserID    int64   `json:"user_id"`
	CreatedAt *string `json:"created_at"`
}

func PlaylistFolder(folder models.PlaylistFolder) PlaylistFolderResource {
	return PlaylistFolderResource{
		Type:      "playlist-folders",
		ID:        folder.ID,
		Name:      folder.Name,
		ParentID:  folder.ParentID,
		UserID:    folder.UserID,
		CreatedAt: formatDate(folder.CreatedAt),
	}
}

func PlaylistFolders(folders []models.PlaylistFolder) []PlaylistFolderResource {
	return mapTo(folders, PlaylistFolder)
}

type PlaylistCollaboratorResource struct {
	Type   string  `json:"type"`
	ID     *string `json:"id"`
	Name   string  `json:"name"`
	Avatar string  `json:"avatar"`
}

func PlaylistCollaborators(members []models.PlaylistMember, view View) []PlaylistCollaboratorResource {
	return mapTo(members, func(member models.PlaylistMember) PlaylistCollaboratorResource {
		return collaborator("playlist_collaborators", member.User, view)
	})
}

func collaborator(kind string, user models.User, view View) PlaylistCollaboratorResource {
	return PlaylistCollaboratorResource{Type: kind, ID: user.PublicID, Name: user.Name, Avatar: view.avatarURL(user)}
}

type PlaylistCollaborationTokenResource struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

func PlaylistCollaborationToken(token models.PlaylistCollaborationToken) PlaylistCollaborationTokenResource {
	return PlaylistCollaborationTokenResource{Type: "playlist_collaboration_tokens", Token: token.Token}
}
