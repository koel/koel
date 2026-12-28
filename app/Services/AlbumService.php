<?php

namespace App\Services;

use App\Enums\SongStorageType;
use App\Exceptions\AlbumNameConflictException;
use App\Models\Album;
use App\Models\Song;
use App\Repositories\AlbumRepository;
use App\Services\Image\ImageStorage;
use App\Services\Scanners\FileScanner;
use App\Values\Album\AlbumUpdateData;
use App\Values\ImageWritingConfig;
use Illuminate\Support\Arr;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\File;
use Symfony\Component\Finder\Finder;

class AlbumService
{
    public function __construct(
        private readonly RichTextSanitizer $richTextSanitizer,
        private readonly AlbumRepository $albumRepository,
        private readonly ImageStorage $imageStorage,
        private readonly Finder $finder,
        private readonly FavoriteService $favoriteService,
        private readonly RatingService $ratingService,
        private readonly TagService $tagService,
        private readonly LibrarySummaryService $librarySummaryService,
        private readonly FileScanner $fileScanner,
    ) {}

    public function updateAlbum(Album $album, AlbumUpdateData $dto): Album
    {
        // Ensure that the album name is unique within the artist
        $existingAlbumWithTheSameName = $this->albumRepository->findOneByArtistAndNameIgnoringCase(
            $album->artist_id,
            $dto->name,
            $album,
        );

        throw_if(
            $existingAlbumWithTheSameName !== null,
            AlbumNameConflictException::class,
            $existingAlbumWithTheSameName,
        );

        $data = $this->imageStorage->storeOptionalImage($dto->cover)->applyToAttributes($dto->toArray(), 'cover');

        $data = $this->richTextSanitizer->applySanitizedToAttributes($data, 'description', $dto->description);

        $album->update($data);

        return $album->refresh();
    }

    /**
     * Move the source album's songs, favorites, ratings, and tags to the target album, then delete the source.
     * The target keeps its own details, including the cover.
     */
    public function mergeAlbums(Album $source, Album $target): Album
    {
        DB::transaction(function () use ($source, $target): void {
            $source->songs()->update(['album_id' => $target->id, 'album_name' => $target->name]);
            $this->favoriteService->transferFavorites($source, $target);
            $this->ratingService->transferRatings($source, $target);
            $this->tagService->transferTags($source, $target);
            $source->delete();
        });

        $this->librarySummaryService->markLibraryChanged();

        return $target->refresh();
    }

    public function storeAlbumCover(Album $album, mixed $source): ?string
    {
        $fileName = $this->imageStorage->storeImage($source);
        $album->cover = $fileName;
        $album->save();

        return $fileName;
    }

    /**
     * Give an album that an edit moved a song into the cover a scan would have found for the song,
     * falling back to the cover of the album the song came from.
     */
    public function fillMissingCoverFromEditedSong(Album $album, Song $song, Album $previousAlbum): void
    {
        if ($this->imageStorage->exists($album->cover)) {
            return;
        }

        if ($song->storage === SongStorageType::LOCAL && File::isReadable($song->path)) {
            $this->trySetAlbumCoverFromLocalSong($album, $song->path);
        }

        if ($this->imageStorage->exists($album->cover)) {
            return;
        }

        $previousCover = $this->imageStorage->get($previousAlbum->cover);

        if ($previousCover) {
            $this->storeAlbumCover($album, $previousCover);
        }
    }

    private function trySetAlbumCoverFromLocalSong(Album $album, string $path): void
    {
        $embeddedCover = rescue(fn () => Arr::get($this->fileScanner->scan($path)->cover, 'data'), report: false);

        if ($embeddedCover) {
            rescue(fn (): ?string => $this->storeAlbumCover($album, $embeddedCover), report: true);
        } else {
            $this->trySetAlbumCoverFromDirectory($album, dirname($path));
        }
    }

    public function trySetAlbumCoverFromDirectory(Album $album, string $directory): void
    {
        $cover = $this->findCachedCoverInDirectory($directory);

        if ($cover && !File::exists($cover)) {
            Cache::forget(cache_key($directory, 'cover'));
            $cover = $this->findCachedCoverInDirectory($directory);
        }

        if ($cover && is_image($cover)) {
            $this->storeAlbumCover($album, $cover);
        }
    }

    private function findCachedCoverInDirectory(string $directory): ?string
    {
        // As directory scanning can be expensive, we cache and reuse the result.
        return Cache::remember(cache_key($directory, 'cover'), now()->addDay(), function () use ($directory): ?string {
            $matches = array_keys(iterator_to_array(
                $this->finder::create()
                    ->depth(0)
                    ->ignoreUnreadableDirs()
                    ->files()
                    ->followLinks()
                    ->name('/(cov|fold)er\.(jpe?g|gif|png|webp|avif)$/i')
                    ->in($directory),
            ));

            return $matches[0] ?? null;
        });
    }

    public function generateAlbumThumbnail(Album $album): string
    {
        $this->imageStorage->storeImage(
            source: $this->imageStorage->get($album->cover),
            config: ImageWritingConfig::make(maxWidth: 48, blur: 10),
            fileName: $album->thumbnail,
        );

        return $album->thumbnail;
    }

    public function generateAlbumSmallCover(Album $album): void
    {
        $current = $album->fresh();

        if ($current?->cover === $album->cover && $current->small_cover) {
            $album->small_cover = $current->small_cover;

            return;
        }

        $album->small_cover = $this->imageStorage->storeImage(
            source: $this->imageStorage->get($album->cover),
            config: ImageWritingConfig::make(maxWidth: 144),
        );

        $album->saveQuietly();
    }

    public function getOrCreateAlbumThumbnail(Album $album): ?string
    {
        if ($album->thumbnail && !$this->imageStorage->exists($album->thumbnail)) {
            $this->generateAlbumThumbnail($album);
        }

        return $album->thumbnail;
    }
}
