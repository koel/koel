<?php

namespace App\Services;

use App\Facades\License;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Genre;
use App\Models\Song;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\ArtistRepository;
use App\Repositories\SongRepository;
use App\Repositories\UserRepository;
use Carbon\CarbonInterface;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Support\Facades\DB;

class LibraryManager
{
    public function __construct(
        private readonly UserRepository $userRepository,
        private readonly SongRepository $songRepository,
        private readonly ArtistRepository $artistRepository,
        private readonly AlbumRepository $albumRepository,
        private readonly TagService $tagService,
    ) {}

    /**
     * Before a user is deleted, give the songs they got from a library scan, and the artists and albums those
     * and other users' songs still use, to another admin. Their uploads are left to be deleted with them.
     */
    public function handOverScannedLibraryOfUser(User $user): void
    {
        $heir = $this->userRepository->findOldestActiveAdminOtherThan($user);

        if (!$heir) {
            return;
        }

        DB::transaction(function () use ($user, $heir): void {
            foreach (array_chunk($this->songRepository->getIdsOfScannedSongsOwnedBy($user), 1_000) as $ids) {
                Song::query()->whereKey($ids)->update(['owner_id' => $heir->id]);
            }

            foreach ($this->artistRepository->getOwnedByUserButUsedByOthers($user) as $artist) {
                $this->handOverArtist($artist, $heir);
            }

            foreach ($this->albumRepository->getOwnedByUserButUsedByOthers($user) as $album) {
                $this->handOverAlbum($album, $heir);
            }
        });
    }

    private function handOverArtist(Artist $artist, User $heir): void
    {
        $heirsArtist = License::isPlus()
            ? $this->artistRepository->findOneBy(['user_id' => $heir->id, 'name' => $artist->name])
            : null;

        if (!$heirsArtist) {
            $artist->update(['user_id' => $heir->id]);

            return;
        }

        $this->tagService->transferTags($artist, $heirsArtist);
        Song::query()->where('artist_id', $artist->id)->update(['artist_id' => $heirsArtist->id]);
        Album::query()->where('artist_id', $artist->id)->update(['artist_id' => $heirsArtist->id]);
    }

    private function handOverAlbum(Album $album, User $heir): void
    {
        $heirsAlbum = License::isPlus()
            ? $this->albumRepository->findOneBy([
                'user_id' => $heir->id,
                'artist_id' => $album->artist_id,
                'name' => $album->name,
            ])
            : null;

        if (!$heirsAlbum) {
            $album->update(['user_id' => $heir->id]);

            return;
        }

        $this->tagService->transferTags($album, $heirsAlbum);
        Song::query()->where('album_id', $album->id)->update(['album_id' => $heirsAlbum->id]);
    }

    /**
     * Songs added or changed after the scan started, such as an upload made while it ran, are kept:
     * the scan may have listed its files before they existed. Timestamps are whole seconds, so a
     * song from the scan's first second counts as one of them.
     */
    public function deleteLocalSongsMissingFromScan(string $scanId, CarbonInterface $scanStartedAt): int
    {
        $songsToDelete = Song::query()
            ->storedLocally()
            ->missingFromScan($scanId)
            ->where('songs.updated_at', '<', $scanStartedAt->copy()->startOfSecond());

        $songsToDelete->chunkById(
            500,
            static fn (Collection $songs) => $songsToDelete->getModel()->queueRemoveFromSearch($songs),
            'songs.id',
            'id',
        );

        return $songsToDelete->delete();
    }

    /**
     * Delete albums, artists, and genres that have no songs, and tags with nothing left on them.
     *
     * @return array<mixed>
     */
    public function prune(bool $dryRun = false): array
    {
        return DB::transaction(function () use ($dryRun): array {
            $albumQuery = self::queryEmptyAlbums();
            $artistQuery = self::queryEmptyArtists();
            $genreQuery = self::queryEmptyGenres();

            $results = [
                'albums' => $albumQuery->get('albums.*'),
                'artists' => $artistQuery->get('artists.*'),
                'genres' => $genreQuery->get('genres.*'),
            ];

            if (!$dryRun) {
                $results['albums']->unsearchable(); // @phpstan-ignore-line
                $results['artists']->unsearchable(); // @phpstan-ignore-line
                $results['genres']->unsearchable(); // @phpstan-ignore-line
                $albumQuery->delete();
                $artistQuery->delete();
                $genreQuery->delete();
                $this->tagService->deleteEmptyTags();
            }

            return $results;
        });
    }

    /**
     * Delete the given songs' albums and artists if they have no songs left.
     *
     * @param Collection<int, Song> $songs
     */
    public function pruneAlbumsAndArtistsOfSongs(Collection $songs): void
    {
        DB::transaction(static function () use ($songs): void {
            $albumQuery = self::queryEmptyAlbums()->whereIn('albums.id', $songs->pluck('album_id')->unique());
            $emptyAlbums = $albumQuery->get('albums.*');
            (new Album())->queueRemoveFromSearch($emptyAlbums);
            $albumQuery->delete();

            $artistIds = $songs->pluck('artist_id')->merge($emptyAlbums->pluck('artist_id'))->unique();
            $artistQuery = self::queryEmptyArtists()->whereIn('artists.id', $artistIds);
            (new Artist())->queueRemoveFromSearch($artistQuery->get('artists.*'));
            $artistQuery->delete();
        });
    }

    /** @return Collection<int, Genre> */
    public function pruneEmptyGenres(): Collection
    {
        return DB::transaction(static function (): Collection {
            $genreQuery = self::queryEmptyGenres();
            $emptyGenres = $genreQuery->get('genres.*');

            (new Genre())->queueRemoveFromSearch($emptyGenres);
            $genreQuery->delete();

            return $emptyGenres;
        });
    }

    /** @return Builder<Album> */
    private static function queryEmptyAlbums(): Builder
    {
        return Album::query()->leftJoin('songs', 'songs.album_id', '=', 'albums.id')->whereNull('songs.album_id');
    }

    /** @return Builder<Artist> */
    private static function queryEmptyArtists(): Builder
    {
        return Artist::query()
            ->leftJoin('songs', 'songs.artist_id', '=', 'artists.id')
            ->leftJoin('albums', 'albums.artist_id', '=', 'artists.id')
            ->whereNull('songs.artist_id')
            ->whereNull('albums.artist_id');
    }

    /** @return Builder<Genre> */
    private static function queryEmptyGenres(): Builder
    {
        return Genre::query()
            ->leftJoin('genre_song', 'genre_song.genre_id', '=', 'genres.id')
            ->whereNull('genre_song.genre_id');
    }
}
