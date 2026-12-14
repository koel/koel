package tools

import (
	"context"
	"fmt"

	"app/enums"
	"app/repositories"
	"app/services/assistant/actions"
	"app/services/favorites"
)

const songsPerRequest = 10

type favoriteInput struct {
	Type  enums.FavoriteableType `json:"type" enum:"playable,album,artist,podcast,radio-station" description:"The type of item to favorite: playable (for songs), album, artist, radio-station, or podcast. Defaults to playable."`
	Query string                 `json:"query,omitempty" description:"Search keywords to find items to favorite. If omitted and type is playable, the currently playing song will be favorited."`
}

func (prompt *Prompt) addToFavorites(ctx context.Context, input favoriteInput) (string, error) {
	items, problem, err := prompt.favoriteables(ctx, input.Type, input.Query)
	if problem != "" || err != nil {
		return problem, err
	}

	ids, names := items.IDsAndNames()
	if len(ids) == 0 {
		return fmt.Sprintf("Could not find any %s(s) to favorite. Please specify a name or make sure a song is currently playing.", input.Type), nil
	}

	if err := favorites.Add(ctx, prompt.Viewer.User, items.Type, ids); err != nil {
		return "", err
	}
	prompt.Action = actions.AddToFavorites{Items: items}

	if len(names) == 1 {
		return fmt.Sprintf(`Added "%s" to your favorites.`, names[0]), nil
	}

	return fmt.Sprintf("Added %d %s(s) to your favorites.", len(names), input.Type), nil
}

type unfavoriteInput struct {
	Type  enums.FavoriteableType `json:"type" enum:"playable,album,artist,podcast,radio-station" description:"The type of item to unfavorite: playable (for songs), album, artist, radio-station, or podcast. Defaults to playable."`
	Query string                 `json:"query,omitempty" description:"Search keywords to find items to remove from favorites. If omitted and type is playable, the currently playing song will be unfavorited."`
}

func (prompt *Prompt) removeFromFavorites(ctx context.Context, input unfavoriteInput) (string, error) {
	items, problem, err := prompt.favoriteables(ctx, input.Type, input.Query)
	if problem != "" || err != nil {
		return problem, err
	}

	ids, names := items.IDsAndNames()
	if len(ids) == 0 {
		return fmt.Sprintf("Could not find any %s(s) to remove from favorites. Please specify a name or make sure a song is currently playing.", input.Type), nil
	}

	if err := favorites.Remove(ctx, prompt.Viewer.User, items.Type, ids); err != nil {
		return "", err
	}
	prompt.Action = actions.RemoveFromFavorites{Items: items}

	if len(names) == 1 {
		return fmt.Sprintf(`Removed "%s" from your favorites.`, names[0]), nil
	}

	return fmt.Sprintf("Removed %d %s(s) from your favorites.", len(names), input.Type), nil
}

// favoriteables is the best match of the query, or up to ten songs. The problem is for the user.
func (prompt *Prompt) favoriteables(ctx context.Context, itemType enums.FavoriteableType, query string) (items actions.Favoriteables, problem string, err error) {
	items.Type = itemType
	if itemType == enums.FavoriteRadioStation && !prompt.Koel.UsesRadio || itemType == enums.FavoritePodcast && !prompt.Koel.UsesPodcasts {
		return items, fmt.Sprintf("The %s feature is turned off on this server.", itemType), nil
	}

	if itemType == enums.FavoritePlayable || itemType == "" {
		items.Type = enums.FavoritePlayable
		items.Songs, err = prompt.songsNamed(ctx, query, songsPerRequest)

		return items, "", err
	}

	if query == "" {
		return items, "", nil
	}

	switch itemType {
	case enums.FavoriteAlbum:
		items.Albums, err = repositories.SearchAlbums(ctx, prompt.Viewer, query, false, repositories.Window{Limit: 1})
	case enums.FavoriteArtist:
		items.Artists, err = repositories.SearchArtists(ctx, prompt.Viewer, query, false, 1)
	case enums.FavoritePodcast:
		items.Podcasts, err = repositories.SearchPodcasts(ctx, prompt.Viewer, query, 1)
	case enums.FavoriteRadioStation:
		items.Stations, err = repositories.SearchRadioStations(ctx, prompt.Viewer, query, 1)
	}

	return items, "", err
}
