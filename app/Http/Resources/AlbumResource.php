<?php

namespace App\Http\Resources;

use App\Facades\License;
use App\Models\Album;
use App\Models\User;
use App\Services\Integrations\MusicBrainzService;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

class AlbumResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        'type',
        'id',
        'name',
        'artist_id',
        'artist_name',
        'cover',
        'small_cover',
        'created_at',
        'mbid',
        'year',
        'length',
        'rating',
        'permissions' => [
            'edit',
        ],
    ];

    public const array PAGINATION_JSON_STRUCTURE = [
        'data' => [
            '*' => self::JSON_STRUCTURE,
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
            '*' => self::JSON_STRUCTURE,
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
        private readonly Album $album,
    ) {
        parent::__construct($album);
    }

    public function for(User $user): self
    {
        $this->user = $user;

        return $this;
    }

    /** @inheritdoc */
    public function toArray(Request $request): array
    {
        // @mago-ignore lint:prefer-first-class-callable
        $isPlus = once(static fn () => License::isPlus());
        $user = $this->user ?? once(static fn () => auth()->user());
        $embedding = $request->routeIs('embeds.payload');
        $musicBrainzEnabled = MusicBrainzService::enabled();

        return [
            'type' => 'albums',
            'id' => $this->album->id,
            'name' => $this->album->name,
            'artist_id' => $this->album->artist->id,
            'artist_name' => $this->album->artist->name,
            'cover' => image_storage_url($this->album->cover),
            'small_cover' => image_storage_url($this->album->small_cover ?: $this->album->cover),
            'created_at' => $this->unless($embedding, $this->album->created_at),
            'mbid' => $this->when($musicBrainzEnabled && !$embedding, $this->album->mbid),
            'year' => $this->album->year,
            'description' => $this->unless($embedding, $this->album->description),
            'is_external' => $this->unless($embedding, fn (): bool => $isPlus && $this->album->user_id !== $user->id),
            'favorite' => $this->unless($embedding, $this->album->favorite),
            'length' => $this->unless($embedding, fn (): float => (float) ($this->album->length ?? 0)),
            'rating' => $this->unless($embedding, fn (): int => (int) ($this->album->rating ?? 0)),
            'permissions' => $this->unless($embedding, fn (): array => [
                'edit' => $user->can('edit', $this->album),
            ]),
        ];
    }
}
