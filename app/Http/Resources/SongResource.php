<?php

namespace App\Http\Resources;

use App\Facades\License;
use App\Models\Song;
use App\Models\User;
use App\Services\Integrations\MusicBrainzService;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Support\Facades\URL;
use Illuminate\Support\Str;

class SongResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        'type',
        'id',
        'title',
        'title_sort',
        'lyrics',
        'album_id',
        'album_name',
        'artist_id',
        'artist_name',
        'album_artist_id',
        'album_artist_name',
        'album_cover',
        'album_small_cover',
        'length',
        'liked',
        'rating',
        'play_count',
        'track',
        'track_label',
        'genre',
        'year',
        'disc',
        'is_public',
        'created_at',
        'mbid',
    ];

    public const array PAGINATION_JSON_STRUCTURE = [
        'data' => [
            0 => self::JSON_STRUCTURE,
        ],
        'links' => [
            'first',
            'last',
            'prev',
            'next',
        ],
        'meta' => [
            'current_page',
            'from',
            'path',
            'per_page',
            'to',
        ],
    ];

    public const array CURSOR_PAGINATION_JSON_STRUCTURE = [
        'data' => [
            0 => self::JSON_STRUCTURE,
        ],
        'links' => [
            'first',
            'last',
            'prev',
            'next',
        ],
        'meta' => [
            'path',
            'per_page',
            'next_cursor',
            'prev_cursor',
        ],
    ];

    private ?User $user = null;

    public function __construct(
        protected Song $song,
    ) {
        parent::__construct($song);
    }

    public static function collection($resource): SongResourceCollection
    {
        return SongResourceCollection::make($resource);
    }

    public function for(User $user): self
    {
        $this->user = $user;

        return $this;
    }

    /** @return array<string, mixed> */
    private function resolvePlusAttributes(bool $embedding): array
    {
        return [
            'loudness' => $this->song->analysis?->loudness,
            'true_peak' => $this->song->analysis?->true_peak,
            'hidden' => $this->unless($embedding, (bool) $this->song->hidden),
        ];
    }

    /** @inheritDoc */
    public function toArray(Request $request): array
    {
        // @mago-ignore lint:prefer-first-class-callable
        $isPlus = once(static fn () => License::isPlus());
        $user = $this->user ?? once(static fn () => auth()->user());
        $embedding = $request->routeIs('embeds.payload');
        $musicBrainzEnabled = MusicBrainzService::enabled();

        $data = [
            'type' => Str::plural($this->song->type->value),
            'id' => $this->song->id,
            'title' => $this->song->title,
            'title_sort' => $this->song->title_sort,
            'lyrics' => $this->unless($embedding, $this->song->lyrics),
            'album_id' => $this->unless($embedding, $this->song->album_id),
            'album_name' => $this->song->album_name,
            'artist_id' => $this->unless($embedding, $this->song->artist_id),
            'artist_name' => $this->song->artist?->name,
            'album_artist_id' => $this->unless($embedding, $this->song->album_artist?->id),
            'album_artist_name' => $this->unless($embedding, $this->song->album_artist?->name),
            'album_cover' => image_storage_url($this->song->album?->cover),
            'album_small_cover' => image_storage_url($this->song->album?->small_cover ?: $this->song->album?->cover),
            'length' => $this->song->length,
            'liked' => $this->unless($embedding, $this->song->favorite), // backwards compatibility
            'favorite' => $this->unless($embedding, $this->song->favorite),
            'rating' => $this->unless($embedding, fn (): int => (int) ($this->song->rating ?? 0)),
            'play_count' => $this->unless($embedding, (int) $this->song->play_count),
            'track' => $this->song->track,
            'track_label' => $this->song->track_label,
            'disc' => $this->unless($embedding, $this->song->disc),
            'genre' => $this->unless($embedding, $this->song->genre),
            'year' => $this->unless($embedding, $this->song->year),
            'is_public' => $this->unless($embedding, $this->song->is_public),
            'created_at' => $this->unless($embedding, $this->song->created_at),
            'mbid' => $this->when($musicBrainzEnabled && !$embedding, $this->song->mbid),
            $this->mergeWhen($isPlus, fn (): array => $this->resolvePlusAttributes($embedding)),
            $this->mergeWhen($embedding, fn (): array => $this->resolveEmbedPlaybackAttributes($request)),
        ];

        if ($this->song->isEpisode()) {
            $data += [
                'episode_description' => $this->unless($embedding, $this->song->episode_metadata->description),
                'episode_link' => $this->song->episode_metadata->link,
                'episode_image' => $this->song->episode_metadata->image ?? $this->song->podcast->image,
                'podcast_id' => $this->unless($embedding, $this->song->podcast->id),
                'podcast_title' => $this->song->podcast->title,
                'podcast_author' => $this->song->podcast->metadata->author,
            ];
        } else {
            $data += [
                'owner_id' => $this->unless($embedding, $this->song->owner->public_id),
                'file_size' => $this->unless($embedding, $this->song->file_size),
                'is_external' => $this->unless($embedding, fn (): bool => $isPlus && !$this->song->ownedBy($user)),
            ];
        }

        return $data;
    }

    /** @return array<string, mixed> */
    private function resolveEmbedPlaybackAttributes(Request $request): array
    {
        return [
            'embed_stream_url' => URL::temporarySignedRoute('embeds.stream', now()->addDay(), [
                'song' => $this->song->id,
                'embed' => $request->route('embed')->id, // @phpstan-ignore-line
                'options' => $request->route('options'),
            ]),
        ];
    }
}
