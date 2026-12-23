<?php

namespace App\Models;

use App\Builders\SongBuilder;
use App\Casts\Podcast\EpisodeMetadataCast;
use App\Casts\SongLyricsCast;
use App\Casts\SongStorageCast;
use App\Casts\SongTitleCast;
use App\Enums\PlayableType;
use App\Enums\SongStorageType;
use App\Models\Concerns\HasMbid;
use App\Models\Concerns\MorphsToFavorites;
use App\Models\Concerns\MorphsToRatings;
use App\Models\Concerns\Songs\HasSongAttributes;
use App\Models\Concerns\Songs\HasSongRelationships;
use App\Models\Concerns\SupportsDeleteWhereValueNotIn;
use App\Models\Contracts\Favoriteable;
use App\Models\Contracts\Rateable;
use App\Observers\SongObserver;
use App\Values\SongStorageMetadata\SongStorageMetadata;
use Carbon\Carbon;
use Database\Factories\SongFactory;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Attributes\ObservedBy;
use Illuminate\Database\Eloquent\Attributes\Unguarded;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Concerns\HasUuids;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Laravel\Scout\Searchable;
use LogicException;
use OwenIt\Auditing\Auditable;
use OwenIt\Auditing\Contracts\Auditable as AuditableContract;
use PhanAn\Poddle\Values\EpisodeMetadata;

/**
 * @property ?Album $album
 * @property ?Artist $album_artist
 * @property ?Artist $artist
 * @property ?Folder $folder
 * @property ?bool $favorite Whether the song is liked by the current user (dynamically calculated)
 * @property ?Carbon $favorited_at When the current user favorited the song, if at all
 * @property ?bool $hidden Whether the current user has hidden the song (dynamically calculated, Koel Plus only)
 * @property ?int $play_count The number of times the song has been played by the current user (dynamically calculated)
 * @property ?Carbon $last_played_at When the current user last played the song, if at all (dynamically calculated)
 * @property ?string $mbid The MusicBrainz recording ID
 * @property ?string $album_name
 * @property ?string $artist_name
 * @property ?string $basename
 * @property ?string $folder_id
 * @property ?string $mime_type The MIME type of the song file, if available
 * @property Carbon $created_at
 * @property Collection<Genre>|array<array-key, Genre> $genres
 * @property SongStorageType $storage
 * @property User $owner
 * @property bool $is_public
 * @property float $length
 * @property string $album_id
 * @property string $artist_id
 * @property int $disc
 * @property int $mtime
 * @property ?string $hash The hash of the song file. Null for legacy songs.
 * @property int $owner_id
 * @property int $track
 * @property ?string $track_label The track's label on a vinyl release, e.g. "A2".
 * @property ?int $year
 * @property ?int $file_size The size in bytes of the song file, if available.
 * @property ?SongAnalysis $analysis The loudness and waveform, if analyzed.
 * @property ?Transcode $preview
 * @property string $id
 * @property string $lyrics
 * @property string $path
 * @property ?string $path_hash
 * @property string $title
 * @property string $title_sort The title songs are sorted by: the file's title sort tag, or the title with a leading article moved to the end
 * @property-read SongStorageMetadata $storage_metadata
 * @property-read ?string $genre The string representation of the genres associated with the song. Readonly.
 *                               To set the genres, use the `syncGenres` method.
 *
 * // The following are only available for collaborative playlists
 * @property-read ?string $collaborator_email The email of the user who added the song to the playlist
 * @property-read ?string $collaborator_name The name of the user who added the song to the playlist
 * @property-read ?string $collaborator_avatar The avatar of the user who added the song to the playlist
 * @property-read ?string $collaborator_public_id The public ID of the user who added the song to the playlist
 * @property-read ?string $added_at The date the song was added to the playlist
 * @property-read PlayableType $type
 *
 * // Podcast episode properties
 * @property ?EpisodeMetadata $episode_metadata
 * @property ?string $episode_guid
 * @property ?string $podcast_id
 * @property ?Podcast $podcast
 *
 * @method static SongFactory factory(...$parameters)
 */
#[ObservedBy(SongObserver::class)]
#[UseEloquentBuilder(SongBuilder::class)]
#[Unguarded]
#[Hidden(['updated_at', 'path', 'path_hash', 'mtime'])]
class Song extends Model implements AuditableContract, Favoriteable, Rateable
{
    use Auditable;
    use HasFactory;
    use HasMbid;
    use HasSongAttributes;
    use HasSongRelationships;
    use HasUuids;
    use MorphsToFavorites;
    use MorphsToRatings;
    use Searchable;
    use SupportsDeleteWhereValueNotIn;

    protected function casts(): array
    {
        return [
            'title' => SongTitleCast::class,
            'lyrics' => SongLyricsCast::class,
            'length' => 'float',
            'file_size' => 'int',
            'mtime' => 'int',
            'track' => 'int',
            'disc' => 'int',
            'year' => 'int',
            'is_public' => 'boolean',
            'storage' => SongStorageCast::class,
            'episode_metadata' => EpisodeMetadataCast::class,
            'favorite' => 'boolean',
            'favorited_at' => 'datetime',
            'hidden' => 'boolean',
            'last_played_at' => 'datetime',
        ];
    }

    protected $with = [
        'album',
        'artist',
        'album.artist',
        'podcast',
        'genres',
        'owner',
    ];

    public static function query(?PlayableType $type = null, ?User $user = null): SongBuilder
    {
        return parent::query()
            ->when($user, static fn (SongBuilder $query) => $query->setScopedUser($user)) // @phpstan-ignore-line
            ->when($type, static fn (SongBuilder $query) => match ($type) { // @phpstan-ignore-line phpcs:ignore
                PlayableType::SONG => $query->whereNull('songs.podcast_id'),
                PlayableType::PODCAST_EPISODE => $query->whereNotNull('songs.podcast_id'),
                default => $query,
            })
            ->addSelect('songs.*');
    }

    public function accessibleBy(User $user): bool
    {
        if ($this->isEpisode()) {
            return $user->subscribedToPodcast($this->podcast);
        }

        if ($this->ownedBy($user)) {
            return true;
        }

        return $this->is_public && $this->owner->organization_id === $user->organization_id;
    }

    public function ownedBy(User $user): bool
    {
        return $this->owner_id === $user->id;
    }

    public static function getPathFromS3BucketAndKey(string $bucket, string $key): string
    {
        return "s3://$bucket/$key";
    }

    /** @inheritdoc */
    public function toSearchableArray(): array
    {
        $array = [
            'id' => $this->id,
            'owner_id' => $this->owner_id,
            'title' => $this->title,
            'type' => $this->type->value,
        ];

        if ($this->episode_metadata?->description) {
            $array['episode_description'] = $this->episode_metadata->description;
        }

        if (
            $this->artist_name
            && $this->artist_name !== Artist::UNKNOWN_NAME
            && $this->artist_name !== Artist::VARIOUS_NAME
        ) {
            $array['artist'] = $this->artist_name;
        }

        return $array;
    }

    public function syncGenres(string|array $genres): void
    {
        $genreNames = is_array($genres) ? $genres : explode(',', $genres);

        $genreIds = collect($genreNames)
            ->map(static fn ($g): string => trim($g))
            ->filter()
            ->unique()
            ->map(static fn (string $name) => Genre::get($name)->id);

        $this->genres()->sync($genreIds);
    }

    public function isEpisode(): bool
    {
        return $this->type === PlayableType::PODCAST_EPISODE;
    }

    public function isScrobbleable(): bool
    {
        return !$this->isEpisode() && !$this->artist?->is_unknown;
    }

    public function genreEqualsTo(string|array $genres): bool
    {
        $genreNames = collect(is_string($genres) ? explode(',', $genres) : $genres)
            ->map(static fn ($g): string => trim($g))
            ->filter()
            ->unique()
            ->sort()
            ->values()
            ->join(', ');

        if (!$this->genre && !$genreNames) {
            return true;
        }

        return $this->genre === $genreNames;
    }

    public function isStoredOnCloud(): bool
    {
        return in_array(
            $this->storage,
            [
                SongStorageType::S3,
                SongStorageType::S3_LAMBDA,
                SongStorageType::DROPBOX,
            ],
            true,
        );
    }

    /**
     * Determine if the song's associated file has been modified since the last scan.
     * This is done by comparing the stored hash or mtime with the corresponding
     * value from the scan information.
     */
    public function isFileModified(int $lastModified): bool
    {
        throw_if($this->isEpisode(), new LogicException('Podcast episodes do not have associated files.'));

        return $this->mtime !== $lastModified;
    }

    public function __toString(): string
    {
        return (string) $this->id;
    }
}
