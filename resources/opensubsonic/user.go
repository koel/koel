package opensubsonic

import (
	"app/enums"
	"app/models"
)

type User struct {
	Username          string `json:"username"`
	Email             string `json:"email"`
	ScrobblingEnabled bool   `json:"scrobblingEnabled"`
	AdminRole         bool   `json:"adminRole"`
	SettingsRole      bool   `json:"settingsRole"`
	DownloadRole      bool   `json:"downloadRole"`
	UploadRole        bool   `json:"uploadRole"`
	PlaylistRole      bool   `json:"playlistRole"`
	CoverArtRole      bool   `json:"coverArtRole"`
	CommentRole       bool   `json:"commentRole"`
	PodcastRole       bool   `json:"podcastRole"`
	StreamRole        bool   `json:"streamRole"`
	JukeboxRole       bool   `json:"jukeboxRole"`
	ShareRole         bool   `json:"shareRole"`
}

func UserOf(user models.User, role enums.Role) User {
	isAdmin := role == enums.RoleAdmin
	managesLibrary := isAdmin || role == enums.RoleManager

	return User{
		Username:          user.Email,
		Email:             user.Email,
		ScrobblingEnabled: true,
		AdminRole:         isAdmin,
		SettingsRole:      true,
		DownloadRole:      true,
		UploadRole:        managesLibrary,
		PlaylistRole:      true,
		CoverArtRole:      managesLibrary,
		PodcastRole:       true,
		StreamRole:        true,
	}
}
