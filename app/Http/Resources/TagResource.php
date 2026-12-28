<?php

namespace App\Http\Resources;

use App\Models\Tag;
use Illuminate\Http\Resources\Json\JsonResource;

class TagResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        'type',
        'id',
        'name',
    ];

    public function __construct(
        private readonly Tag $tag,
    ) {
        parent::__construct($tag);
    }

    /** @inheritdoc */
    public function toArray($request): array
    {
        return [
            'type' => 'tags',
            'id' => $this->tag->id,
            'name' => $this->tag->name,
            'item_count' => $this->when(
                isset($this->tag->songs_count),
                fn () => (
                    $this->tag->songs_count
                    + $this->tag->albums_count
                    + $this->tag->artists_count
                    + $this->tag->podcasts_count
                    + $this->tag->radio_stations_count
                ),
            ),
        ];
    }
}
