package enums

// PlaylistRole is what a member of a playlist is to it.
type PlaylistRole string

const (
	PlaylistOwner        PlaylistRole = "owner"
	PlaylistCollaborator PlaylistRole = "collaborator"
)
