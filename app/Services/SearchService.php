<?php

namespace App\Services;

use App\Models\Album;
use App\Models\Artist;
use App\Models\Song;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\ArtistRepository;
use App\Repositories\PodcastRepository;
use App\Repositories\RadioStationRepository;
use App\Repositories\SongRepository;
use App\Repositories\TagRepository;
use App\Values\ExcerptSearchResult;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Str;
use Throwable;

class SearchService
{
    public const int DEFAULT_EXCERPT_RESULT_LIMIT = 6;
    public const int DEFAULT_SONG_RESULT_LIMIT = 500;
    public const int DEFAULT_LIST_FILTER_RESULT_LIMIT = 100;
    private const int MATCHED_TAG_LIMIT = 3;

    public function __construct(
        private readonly SongRepository $songRepository,
        private readonly ArtistRepository $artistRepository,
        private readonly AlbumRepository $albumRepository,
        private readonly PodcastRepository $podcastRepository,
        private readonly RadioStationRepository $radioStationRepository,
        private readonly TagRepository $tagRepository,
    ) {}

    public function excerptSearch(
        string $keywords,
        int $limit = self::DEFAULT_EXCERPT_RESULT_LIMIT,
        ?User $scopedUser = null,
    ): ExcerptSearchResult {
        $scopedUser ??= auth()->user();

        $results = [];

        foreach ([
            $this->songRepository,
            $this->artistRepository,
            $this->albumRepository,
            $this->podcastRepository,
            $this->radioStationRepository,
        ] as $repository) {
            try {
                $results[] = $repository->search($keywords, $limit, $scopedUser);
            } catch (Throwable $e) {
                Log::error('Scout search failed', ['exception' => $e]);
                $results[] = new Collection();
            }
        }

        [$songs, $artists, $albums, $podcasts, $radioStations] = $results;
        $tagIds = $this->getIdsOfBestMatchingTags($keywords, $scopedUser);

        if ($tagIds) {
            $songs = self::concatUnique(
                $this->songRepository->getByAnyTag($tagIds, $scopedUser, $limit),
                $songs,
                $limit,
            );
            $artists = self::concatUnique(
                $this->artistRepository->getByAnyTag($tagIds, $scopedUser, $limit),
                $artists,
                $limit,
            );
            $albums = self::concatUnique(
                $this->albumRepository->getByAnyTag($tagIds, $scopedUser, $limit),
                $albums,
                $limit,
            );
            $podcasts = self::concatUnique(
                $this->podcastRepository->getByAnyTag($tagIds, $scopedUser, $limit),
                $podcasts,
                $limit,
            );
            $radioStations = self::concatUnique(
                $this->radioStationRepository->getByAnyTag($tagIds, $scopedUser, $limit),
                $radioStations,
                $limit,
            );
        }

        return ExcerptSearchResult::make($songs, $artists, $albums, $podcasts, $radioStations);
    }

    /**
     * Rank a tag named exactly the keywords first, then one whose name starts with them, then the rest.
     *
     * @return array<string>
     */
    private function getIdsOfBestMatchingTags(string $keywords, User $user): array
    {
        $keywords = Str::lower($keywords);

        return $this->tagRepository
            ->getOwnedByNameMatching($user, $keywords)
            ->sortBy([
                static fn (Tag $tag, Tag $other): int => (
                    self::rankTag($tag, $keywords) <=> self::rankTag($other, $keywords)
                ),
                static fn (Tag $tag, Tag $other): int => Str::lower($tag->name) <=> Str::lower($other->name),
            ])
            ->take(self::MATCHED_TAG_LIMIT)
            ->pluck('id')
            ->all();
    }

    private static function rankTag(Tag $tag, string $keywords): int
    {
        $name = Str::lower($tag->name);

        return match (true) {
            $name === $keywords => 0,
            Str::startsWith($name, $keywords) => 1,
            default => 2,
        };
    }

    private static function concatUnique(Collection $first, Collection $then, int $limit): Collection
    {
        return $first
            ->concat($then)
            ->unique(static fn (Model $model) => $model->getKey())
            ->take($limit)
            ->values();
    }

    /** @return Collection|array<array-key, Song> */
    public function searchSongs(
        string $keywords,
        ?User $scopedUser = null,
        int $limit = self::DEFAULT_SONG_RESULT_LIMIT,
    ): Collection {
        $scopedUser ??= auth()->user();
        $songs = $this->songRepository->search($keywords, $limit, $scopedUser);
        $tagIds = $this->getIdsOfBestMatchingTags($keywords, $scopedUser);

        return $tagIds
            ? self::concatUnique($this->songRepository->getByAnyTag($tagIds, $scopedUser, $limit), $songs, $limit)
            : $songs;
    }

    /** @return Collection<int, Album> */
    public function searchAlbums(
        string $keywords,
        ?User $scopedUser = null,
        bool $favoritesOnly = false,
        int $limit = self::DEFAULT_LIST_FILTER_RESULT_LIMIT,
    ): Collection {
        if (!$favoritesOnly) {
            return $this->albumRepository->search($keywords, $limit, $scopedUser);
        }

        return $this->albumRepository
            ->search($keywords, PHP_INT_MAX, $scopedUser)
            ->filter(static fn (Album $album) => $album->favorite)
            ->take($limit)
            ->values();
    }

    /** @return Collection<int, Artist> */
    public function searchArtists(
        string $keywords,
        ?User $scopedUser = null,
        bool $favoritesOnly = false,
        int $limit = self::DEFAULT_LIST_FILTER_RESULT_LIMIT,
    ): Collection {
        if (!$favoritesOnly) {
            return $this->artistRepository->search($keywords, $limit, $scopedUser);
        }

        return $this->artistRepository
            ->search($keywords, PHP_INT_MAX, $scopedUser)
            ->filter(static fn (Artist $artist) => $artist->favorite)
            ->take($limit)
            ->values();
    }
}
