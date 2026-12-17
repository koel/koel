package playlistradios

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/process"
	"go.laravel.com/task"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/onair"
	"app/services/streamsources"
	"app/services/transcoding"
	"app/services/viewers"
	"app/values"
)

const (
	// linkCheckInterval is how often a playing station checks that its link still exists, as a deleted playlist, or
	// another process, may end it.
	linkCheckInterval = 10 * time.Second

	// silenceLimit is how long ffmpeg may go without output before the song counts as failed.
	silenceLimit = 30 * time.Second

	remoteReadTimeout = 15 * time.Second

	// linkAge is how old a link may be when its song starts, as it was made when the song before started.
	linkAge = 30 * time.Minute
)

var (
	errLinkGone = errors.New("the station's link is gone")
	errSongGone = errors.New("the song is gone")
)

// player plays a station's songs one after the other. ffmpeg turns each into MP3 of one format, so that they follow one
// another in a single stream.
type player struct {
	token         string
	bitRate       int
	send          func(segment onair.Segment)
	pacer         *pacer
	linkCheckedAt time.Time
}

// preparedSong is a song with where its audio is, or why it has none.
type preparedSong struct {
	song       models.Song
	source     values.StreamSource
	err        error
	preparedAt time.Time
}

// run plays loop after loop, until the station's link or source is gone, or a whole loop gives no audio. It starts where
// the station would be had it played all along, and reads the songs afresh for each loop.
func (player *player) run(ctx context.Context) error {
	for loop, isFirst := int64(0), true; ; loop, isFirst = loop+1, false {
		radio, err := repositories.FindPlaylistRadio(ctx, player.token)
		if radio == nil || err != nil {
			return err
		}

		viewer, songs, err := songsOf(ctx, *radio)
		if len(songs) == 0 || err != nil {
			return err
		}

		elapsed := max(0, date.Now(ctx).Sub(radio.StartedAt).Truncate(time.Second)).Seconds()
		if isFirst {
			loop = loopsPlayed(lengthsOf(songs), elapsed)
		}

		ordered := make([]repositories.SongLength, len(songs))
		for position, index := range playingOrder(*radio, len(songs), loop) {
			ordered[position] = songs[index]
		}

		var start int
		var offset float64
		if isFirst {
			start, offset = locate(lengthsOf(ordered), elapsed)
		}

		isWholeLoop := start == 0 && offset == 0
		hasPlayed, err := player.playLoop(ctx, viewer, ordered[start:], offset)
		if errors.Is(err, errLinkGone) || err == nil && isWholeLoop && !hasPlayed {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// playLoop finds the next song's audio while one plays, so a song that has to be fetched starts without a gap. It
// reports whether any song gave audio.
func (player *player) playLoop(ctx context.Context, viewer repositories.Viewer, songs []repositories.SongLength, offset float64) (bool, error) {
	var hasPlayed bool
	current := loadAndPrepare(ctx, viewer, songs[0].ID)

	for index := range songs {
		var next preparedSong

		err := task.Run(ctx,
			func(ctx context.Context) error {
				playing, err := player.play(ctx, current, offset)
				hasPlayed = hasPlayed || playing

				return err
			},
			func(ctx context.Context) error {
				if index+1 < len(songs) {
					next = loadAndPrepare(ctx, viewer, songs[index+1].ID)
				}

				return nil
			},
		)
		if err != nil {
			return hasPlayed, err
		}

		current, offset = next, 0
	}

	return hasPlayed, nil
}

func loadAndPrepare(ctx context.Context, viewer repositories.Viewer, id string) preparedSong {
	song, err := repositories.FindSongForViewer(ctx, viewer, id)
	if song == nil || err != nil {
		return preparedSong{song: models.Song{ID: id}, err: cmp.Or(err, errSongGone)}
	}

	return prepare(ctx, *song)
}

func prepare(ctx context.Context, song models.Song) preparedSong {
	source, err := streamsources.Of(ctx, song, streamsources.Request{StreamsFile: true})

	return preparedSong{song: song, source: source, err: err, preparedAt: time.Now()}
}

// play reports whether the song gave audio. Only the end of the station is an error.
func (player *player) play(ctx context.Context, prepared preparedSong, offset float64) (bool, error) {
	if prepared.source.IsRedirect() && time.Since(prepared.preparedAt) > linkAge {
		prepared = prepare(ctx, prepared.song)
	}

	if prepared.err != nil {
		slog.WarnContext(ctx, "A playlist radio skips a song", "song", prepared.song.ID, "error", prepared.err)

		return false, nil
	}

	ffmpeg := services.From(ctx).Streaming.FFmpegPath()
	if ffmpeg == "" {
		return false, transcoding.ErrFFmpegMissing
	}

	songCtx, endSong := context.WithCancelCause(ctx)
	defer endSong(nil)

	broadcast := &broadcast{ctx: songCtx, end: endSong, player: player, title: streamTitle(prepared.song)}
	result, err := process.Quietly().
		Timeout(0).
		IdleTimeout(silenceLimit).
		Stdout(broadcast).
		Run(songCtx, ffmpeg, mp3Arguments(prepared.source, offset, player.bitRate)...)

	if songCtx.Err() != nil {
		return broadcast.hasAudio, context.Cause(songCtx)
	}

	if err != nil || !result.Successful() {
		slog.WarnContext(ctx, "A playlist radio couldn't play a song to its end", "song", prepared.song.ID, "error", withoutLink(err, prepared.source))
	}

	return broadcast.hasAudio, nil
}

// withoutLink keeps the link out of the log, since anyone can play the song with it. The error has the whole command.
func withoutLink(err error, source values.StreamSource) string {
	if err == nil {
		return ""
	}

	if !source.IsRedirect() {
		return err.Error()
	}

	link, _, _ := strings.Cut(source.RedirectURL, "?")

	return strings.ReplaceAll(err.Error(), source.RedirectURL, link)
}

// broadcast sends the audio ffmpeg writes to the listeners. It writes no faster than the audio plays, which holds
// ffmpeg back too.
type broadcast struct {
	ctx      context.Context
	end      context.CancelCauseFunc
	player   *player
	title    string
	hasAudio bool
}

func (broadcast *broadcast) Write(audio []byte) (int, error) {
	player := broadcast.player
	broadcast.hasAudio = true

	player.send(onair.Segment{Audio: bytes.Clone(audio), Title: broadcast.title})
	player.pacer.sent += int64(len(audio))

	if err := player.checkLink(broadcast.ctx); err != nil {
		broadcast.end(err)

		return 0, err
	}

	if err := task.Sleep(broadcast.ctx, player.pacer.delay(time.Since(player.pacer.started))); err != nil {
		return 0, err
	}

	return len(audio), nil
}

func (player *player) checkLink(ctx context.Context) error {
	if player.linkCheckedAt.IsZero() {
		player.linkCheckedAt = time.Now()
	}

	if time.Since(player.linkCheckedAt) < linkCheckInterval {
		return nil
	}
	player.linkCheckedAt = time.Now()

	radio, err := repositories.FindPlaylistRadio(ctx, player.token)
	if err == nil && radio == nil {
		return errLinkGone
	}

	return err
}

// songsOf is what the station plays: the playlist, the genre, the artist or the library's songs as its owner sees them,
// or the user's favorites.
func songsOf(ctx context.Context, radio models.PlaylistRadio) (repositories.Viewer, []repositories.SongLength, error) {
	switch {
	case radio.GenreID != nil:
		return songsForUser(ctx, *radio.OwnerID, func(ctx context.Context, viewer repositories.Viewer) ([]repositories.SongLength, error) {
			return repositories.GetRadioSongLengthsInGenre(ctx, viewer, *radio.GenreID)
		})
	case radio.ArtistID != nil:
		return songsForUser(ctx, *radio.OwnerID, func(ctx context.Context, viewer repositories.Viewer) ([]repositories.SongLength, error) {
			return repositories.GetRadioSongLengthsOfArtist(ctx, viewer, *radio.ArtistID)
		})
	case radio.LibraryOwnerID != nil:
		return songsForUser(ctx, *radio.LibraryOwnerID, repositories.GetRadioSongLengthsInLibrary)
	case radio.PlaylistID == nil:
		return songsForUser(ctx, *radio.UserID, repositories.GetFavoriteSongLengths)
	}

	playlist, err := repositories.GetPlaylistWithMembers(ctx, *radio.PlaylistID)
	if db.IsNotFound(err) {
		return repositories.Viewer{}, nil, nil
	}
	if err != nil {
		return repositories.Viewer{}, nil, err
	}

	owner, hasOwner := playlist.Owner()
	if !hasOwner {
		return repositories.Viewer{}, nil, nil
	}

	viewer, err := viewers.Of(ctx, owner)
	if err != nil {
		return viewer, nil, err
	}

	var songs []repositories.SongLength
	if playlist.IsSmart() {
		songs, err = repositories.GetSongLengthsOfSmartPlaylist(ctx, viewer, playlist)
	} else {
		songs, err = repositories.GetSongLengthsOfStandardPlaylist(ctx, viewer, playlist)
	}

	return viewer, songs, err
}

func songsForUser(
	ctx context.Context,
	userID int64,
	getSongs func(ctx context.Context, viewer repositories.Viewer) ([]repositories.SongLength, error),
) (repositories.Viewer, []repositories.SongLength, error) {
	user, err := repositories.FindUser(ctx, userID)
	if user == nil || err != nil {
		return repositories.Viewer{}, nil, err
	}

	viewer, err := viewers.Of(ctx, *user)
	if err != nil {
		return viewer, nil, err
	}

	songs, err := getSongs(ctx, viewer)

	return viewer, songs, err
}

func lengthsOf(songs []repositories.SongLength) []float64 {
	lengths := make([]float64, len(songs))
	for i, song := range songs {
		lengths[i] = song.Length
	}

	return lengths
}

func streamTitle(song models.Song) string {
	if song.ArtistName == nil || *song.ArtistName == "" {
		return song.Title()
	}

	return *song.ArtistName + " - " + song.Title()
}

// mp3Arguments make ffmpeg read at the speed the song plays, so it never runs far ahead of the station.
func mp3Arguments(source values.StreamSource, offset float64, bitRate int) []string {
	arguments := []string{"-nostdin", "-hide_banner", "-loglevel", "error"}
	if offset > 0 {
		arguments = append(arguments, "-ss", fmt.Sprintf("%.3f", offset))
	}

	input := source.Path
	if source.IsRedirect() {
		input = source.RedirectURL
		arguments = append(arguments, "-rw_timeout", strconv.FormatInt(remoteReadTimeout.Microseconds(), 10))
	}

	return append(arguments,
		"-readrate", "1", "-readrate_initial_burst", strconv.Itoa(burstSeconds),
		"-i", input,
		"-map", "0:a:0", "-vn", "-ac", "2", "-ar", "44100",
		"-c:a", "libmp3lame", "-b:a", strconv.Itoa(bitRate)+"k",
		"-write_xing", "0", "-id3v2_version", "0",
		"-f", "mp3", "-",
	)
}
