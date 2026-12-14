package console

import (
	"context"
	"flag"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/str"

	"app/repositories"
	"app/services"
	"app/services/encyclopedia"
	"app/services/mbids"
	"app/services/musicbrainz"
)

// untilItsTurn is longer than any command runs, and MusicBrainz is never that busy.
const untilItsTurn = 365 * 24 * time.Hour

type FetchMBIDs struct{}

func (*FetchMBIDs) Name() string { return "koel:fetch-mbids" }

func (*FetchMBIDs) Description() string {
	return "Attempt to fetch missing MusicBrainz identifiers for albums, artists and songs."
}

func (command *FetchMBIDs) Run(ctx context.Context, c *console.Console) error {
	if !musicbrainz.IsEnabled(ctx) {
		c.Error("MusicBrainz is disabled. Enable it before running this command.")

		return console.Exit(1)
	}

	albumCount, err := repositories.CountAlbumsWithIncompleteMBIDs(ctx)
	if err != nil {
		return err
	}

	artistCount, err := repositories.CountArtistsWithoutMBID(ctx)
	if err != nil {
		return err
	}

	if albumCount == 0 && artistCount == 0 {
		c.Info("Every album, artist and song already has an identifier.")

		return nil
	}

	ctx = musicbrainz.WaitForTurns(ctx, untilItsTurn)

	if err := fillAlbums(ctx, c, albumCount); err != nil {
		return err
	}

	if err := fillArtists(ctx, c, artistCount); err != nil {
		return err
	}

	c.Info("Done. Run the command again to continue where an interrupted run left off.")

	return nil
}

func fillAlbums(ctx context.Context, c *console.Console, total int) error {
	c.Infof("Looking up %d %s.", total, str.Plural("album", total))
	progress := c.Progress(total, "Albums")

	for album, err := range repositories.LazyGetAlbumsWithIncompleteMBIDs(ctx) {
		if err == nil {
			progress.Message(album.Name() + " - " + album.Artist.Name())
			err = mbids.FillAlbum(ctx, &album)
		}

		if err == nil {
			err = ctx.Err()
		}

		if err != nil {
			progress.Fail("Looking up albums stopped.")

			return err
		}

		progress.Advance(1)
	}

	progress.Finish("Albums done.")

	return nil
}

func fillArtists(ctx context.Context, c *console.Console, total int) error {
	c.Infof("Looking up %d %s.", total, str.Plural("artist", total))
	progress := c.Progress(total, "Artists")

	for artist, err := range repositories.LazyGetArtistsWithoutMBID(ctx) {
		if err == nil {
			progress.Message(artist.Name())
			err = mbids.FillArtist(ctx, &artist)
		}

		if err == nil {
			err = ctx.Err()
		}

		if err != nil {
			progress.Fail("Looking up artists stopped.")

			return err
		}

		progress.Advance(1)
	}

	progress.Finish("Artists done.")

	return nil
}

type FetchArtwork struct {
	delay uint
}

func (*FetchArtwork) Name() string { return "koel:fetch-artwork" }

func (*FetchArtwork) Description() string {
	return "Attempt to fetch artist and album artworks from available sources."
}

func (command *FetchArtwork) Flags(flags *flag.FlagSet) {
	flags.UintVar(&command.delay, "delay", 1, "Time in seconds between requests to avoid rate limits")
}

func (command *FetchArtwork) Run(ctx context.Context, c *console.Console) error {
	if !services.From(ctx).Koel.UsesSpotify() && !musicbrainz.IsEnabled(ctx) {
		c.Error("Please configure Spotify and/or MusicBrainz integration first.")

		return console.Exit(1)
	}

	ctx = musicbrainz.WaitForTurns(ctx, untilItsTurn)

	if err := command.fetchArtistImages(ctx, c); err != nil {
		return err
	}

	if err := command.fetchAlbumCovers(ctx, c); err != nil {
		return err
	}

	c.Success("All done!")

	return nil
}

func (command *FetchArtwork) fetchArtistImages(ctx context.Context, c *console.Console) error {
	c.Info("Fetching artist images...")

	for artist, err := range repositories.LazyGetStandardArtistsWithoutImage(ctx) {
		if err != nil {
			return err
		}

		if err := encyclopedia.ForgetArtist(ctx, artist); err != nil {
			return err
		}

		if _, err := encyclopedia.OfArtist(ctx, &artist); err != nil {
			return err
		}

		reportArtwork(c, artist.Name(), artist.Image)

		if err := command.pause(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (command *FetchArtwork) fetchAlbumCovers(ctx context.Context, c *console.Console) error {
	c.Info("Fetching album covers...")

	for album, err := range repositories.LazyGetIdentifiableAlbumsWithoutCover(ctx) {
		if err != nil {
			return err
		}

		if err := encyclopedia.ForgetAlbum(ctx, album); err != nil {
			return err
		}

		if _, err := encyclopedia.OfAlbum(ctx, &album); err != nil {
			return err
		}

		reportArtwork(c, album.Name()+" - "+album.Artist.Name(), album.Cover)

		if err := command.pause(ctx); err != nil {
			return err
		}
	}

	return nil
}

func reportArtwork(c *console.Console, name string, image *string) {
	if image == nil || *image == "" {
		c.Linef("%s %s", name, c.Paint(console.Error, "Failed"))
	} else {
		c.Linef("%s %s", name, c.Paint(console.Success, "OK"))
	}
}

func (command *FetchArtwork) pause(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Duration(command.delay) * time.Second):
		return nil
	}
}
