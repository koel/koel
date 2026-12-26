package repositories

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support"
)

const (
	folderSongsLimit   = 500
	folderSongsPerPage = 50
)

// FindFolder is nil for an ID no folder has.
func FindFolder(ctx context.Context, id string) (*models.Folder, error) {
	return optional(model.Query[models.Folder]().WhereEq("id", id).First(ctx))
}

// GetBrowsableSubfolders is the subfolders of the folder, or of the library's root without one.
func GetBrowsableSubfolders(ctx context.Context, user models.User, folder *models.Folder) ([]models.Folder, error) {
	subfolders, err := model.Query[models.Folder]().Scope(inParent(folder)).OrderBy("path").Get(ctx)

	return onlyBrowsable(subfolders, user), err
}

func inParent(folder *models.Folder) func(*model.Builder[models.Folder]) *model.Builder[models.Folder] {
	return func(folders *model.Builder[models.Folder]) *model.Builder[models.Folder] {
		if folder == nil {
			return folders.WhereNull("parent_id")
		}

		return folders.WhereEq("parent_id", folder.ID)
	}
}

// GetFolderAncestors is the folders above the folder, from the top down.
func GetFolderAncestors(ctx context.Context, folder models.Folder) ([]models.Folder, error) {
	var hashes []string
	for position, character := range folder.Path {
		if character == '/' && position > 0 {
			hashes = append(hashes, support.SimpleHash(strings.Trim(folder.Path[:position], "/")))
		}
	}

	ancestors, err := getByIDs(ctx, model.Query[models.Folder](), "hash", hashes)
	slices.SortFunc(ancestors, func(one, other models.Folder) int { return len(one.Path) - len(other.Path) })

	return ancestors, err
}

// GetEmptyFolders is the folders with no song and no subfolder.
func GetEmptyFolders(ctx context.Context) ([]models.Folder, error) {
	return model.Query[models.Folder]().DoesntHave("songs").DoesntHave("subfolders").Get(ctx)
}

// LockEmptyFolders is LockEmptyAlbums for folders without any song or subfolder.
func LockEmptyFolders(ctx context.Context, ids []string) ([]models.Folder, error) {
	return lockUnused[models.Folder](ctx, ids, func(ctx context.Context, ids []string) ([]string, error) {
		withSongs, err := model.Query[models.Song]().WhereIn("folder_id", ids).SharedLock().Pluck[string](ctx, "folder_id")
		if err != nil {
			return nil, err
		}

		withSubfolders, err := model.Query[models.Folder]().WhereIn("parent_id", ids).SharedLock().Pluck[string](ctx, "parent_id")

		return append(withSongs, withSubfolders...), err
	})
}

func GetBrowsableFolders(ctx context.Context, user models.User, ids []string) ([]models.Folder, error) {
	folders, err := getByIDs(ctx, model.Query[models.Folder](), "id", ids)

	return onlyBrowsable(folders, user), err
}

func onlyBrowsable(folders []models.Folder, user models.User) []models.Folder {
	return slices.DeleteFunc(folders, func(folder models.Folder) bool { return !folder.IsBrowsableBy(user) })
}

// GetSongsInFolder is the songs right in the folder, or at the library's root without one.
func GetSongsInFolder(ctx context.Context, viewer Viewer, folder *models.Folder) ([]models.Song, error) {
	return songsWithDetails(viewer).Scope(inFolder(folder)).OrderBy("path").Limit(folderSongsLimit).Get(ctx)
}

// PaginateLocalSongsInFolder leaves out songs in a cloud storage, which have no place on disk.
func PaginateLocalSongsInFolder(ctx context.Context, viewer Viewer, folder *models.Folder, request PageRequest) (Page[models.Song], error) {
	request.ByCursor = true
	songs := songsWithDetails(viewer).Scope(storedLocally).Scope(inFolder(folder))
	byPath := sortByColumn("path", db.Asc, func(song models.Song) any { return song.Path })

	return paginate(ctx, songs, []sortKey[models.Song]{byPath}, func(song models.Song) any { return song.ID }, request, folderSongsPerPage)
}

func inFolder(folder *models.Folder) func(*model.Builder[models.Song]) *model.Builder[models.Song] {
	return func(songs *model.Builder[models.Song]) *model.Builder[models.Song] {
		if folder == nil {
			return songs.WhereNull("folder_id")
		}

		return songs.WhereEq("folder_id", folder.ID)
	}
}

// GetSongsUnderFolders is the songs anywhere in the folders.
func GetSongsUnderFolders(ctx context.Context, viewer Viewer, folders []models.Folder) ([]models.Song, error) {
	ids, err := idsWithDescendants(ctx, folders)
	if err != nil {
		return nil, err
	}

	var found []models.Song
	for chunk := range slices.Chunk(ids, idsPerQuery) {
		songs, err := songsWithDetails(viewer).WhereIn("folder_id", chunk).OrderBy("path").Limit(folderSongsLimit).Get(ctx)
		if err != nil {
			return nil, err
		}

		found = append(found, songs...)
	}

	if len(ids) > idsPerQuery {
		slices.SortFunc(found, func(one, other models.Song) int { return strings.Compare(one.Path, other.Path) })
	}

	return found[:min(len(found), folderSongsLimit)], nil
}

func idsWithDescendants(ctx context.Context, folders []models.Folder) ([]string, error) {
	level := make([]string, len(folders))
	for i, folder := range folders {
		level[i] = folder.ID
	}

	ids := slices.Clone(level)
	for len(level) > 0 {
		var children []string
		for chunk := range slices.Chunk(level, idsPerQuery) {
			found, err := model.Query[models.Folder]().WhereIn("parent_id", chunk).Pluck[string](ctx, "id")
			if err != nil {
				return nil, err
			}

			children = append(children, found...)
		}

		ids = append(ids, children...)
		level = children
	}

	slices.Sort(ids)

	return slices.Compact(ids), nil
}
