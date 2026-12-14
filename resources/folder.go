package resources

import "app/models"

type FolderResource struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	ParentID  *string `json:"parent_id"`
	Name      string  `json:"name"`
	IsUploads bool    `json:"is_uploads"`
}

// FolderViewResource is a folder with its way up and down. The current folder is nil at the library's root.
type FolderViewResource struct {
	Current    *FolderResource  `json:"current"`
	Ancestors  []FolderResource `json:"ancestors"`
	Subfolders []FolderResource `json:"subfolders"`
}

func FolderView(current *models.Folder, ancestors, subfolders []models.Folder) FolderViewResource {
	view := FolderViewResource{Ancestors: mapTo(ancestors, folder), Subfolders: mapTo(subfolders, folder)}
	if current != nil {
		view.Current = new(folder(*current))
	}

	return view
}

// folder needs a folder the viewer may browse, so an uploads folder is always their own.
func folder(folder models.Folder) FolderResource {
	resource := FolderResource{
		Type:      "folders",
		ID:        folder.ID,
		ParentID:  folder.ParentID,
		Name:      folder.Name(),
		IsUploads: folder.IsUploadsFolder(),
	}

	if resource.IsUploads {
		resource.Name = "Your uploads"
	}

	return resource
}

// SongFileResource is a song as the media browser lists it, with its file's name.
type SongFileResource struct {
	SongResource
	Basename string `json:"basename"`
}

func SongFiles(songs []models.Song, view View) []SongFileResource {
	return mapTo(songs, func(song models.Song) SongFileResource {
		return SongFileResource{SongResource: Song(song, view), Basename: song.Basename()}
	})
}
