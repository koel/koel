package console

import (
	"context"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/enums"
	"app/services"
	"app/services/library"
	"app/services/users"
)

var (
	collectableTags = []string{string(enums.TagYear), string(enums.TagGenre)}
	tagsToCollect   = []enums.ScanTag{
		enums.TagTitle, enums.TagAlbum, enums.TagArtist, enums.TagAlbumArtist, enums.TagTrack, enums.TagDisc,
		enums.TagYear, enums.TagGenre, enums.TagLyrics, enums.TagCover,
	}
)

type CollectTags struct{}

func (*CollectTags) Name() string        { return "koel:tags:collect" }
func (*CollectTags) Description() string { return "Read the given tags of every song again" }

func (*CollectTags) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "tag", Description: "The tags to collect: year, genre", Required: true, Many: true}}
}

func (*CollectTags) Run(ctx context.Context, c *console.Console) error {
	for _, tag := range c.Args {
		if !slices.Contains(collectableTags, tag) {
			c.Errorf("Unknown tag %s. Collect year or genre.", tag)

			return console.Exit(invalid)
		}
	}

	mediaPath, err := requireLocalMediaPath(ctx, c)
	if mediaPath == "" || err != nil {
		return err
	}

	owner, err := users.GetOrCreateFirstAdmin(ctx)
	if err != nil {
		return err
	}

	var ignores []enums.ScanTag
	for _, tag := range tagsToCollect {
		if !slices.Contains(c.Args, string(tag)) {
			ignores = append(ignores, tag)
		}
	}

	config := library.ScanConfiguration{
		Owner:                   owner,
		MakesPublic:             true,
		ExtractsFolderStructure: true,
		Force:                   true,
		Ignores:                 ignores,
	}

	return scanLibrary(ctx, c, mediaPath, config, max(services.From(ctx).Koel.ScanJobs, 1))
}

type ExtractFolders struct{}

func (*ExtractFolders) Name() string        { return "koel:extract-folders" }
func (*ExtractFolders) Description() string { return "Build the folder tree of songs that have none" }

func (*ExtractFolders) Run(ctx context.Context, c *console.Console) error {
	mediaPath, err := requireLocalMediaPath(ctx, c)
	if mediaPath == "" || err != nil {
		return err
	}

	c.Info("Extracting folders from the song paths...")
	spinner := c.Spinner("Extracting folders")

	if err := library.ExtractFolders(ctx); err != nil {
		spinner.Fail("Extracting failed.")

		return err
	}

	spinner.Finish("Done!")

	return nil
}

func requireLocalMediaPath(ctx context.Context, c *console.Console) (string, error) {
	if services.From(ctx).Koel.StorageDriver != enums.LocalStorage {
		c.Error("This command only works with the local storage driver.")

		return "", console.Exit(invalid)
	}

	mediaPath, err := library.MediaPath(ctx)
	if err != nil {
		return "", err
	}

	if mediaPath == "" {
		c.Error("The media path is not set. Please set it up first.")

		return "", console.Exit(invalid)
	}

	return mediaPath, nil
}
