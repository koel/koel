<?php

namespace App\Http\Resources;

use App\Models\Tag;
use App\Values\TaggedSongsSummary;
use Illuminate\Http\Resources\Json\JsonResource;

class TagResource extends JsonResource
{
    private ?TaggedSongsSummary $songsSummary = null;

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

    public function withSongsSummary(TaggedSongsSummary $summary): self
    {
        $this->songsSummary = $summary;

        return $this;
    }

    /** @inheritdoc */
    public function toArray($request): array
    {
        return [
            'type' => 'tags',
            'id' => $this->tag->id,
            'name' => $this->tag->name,
            'song_count' => $this->when($this->songsSummary !== null, fn (): int => $this->songsSummary->songCount),
            'length' => $this->when($this->songsSummary !== null, fn (): float => $this->songsSummary->length),
            'item_count' => $this->when(
                isset($this->tag->songs_count),
                fn (): int => (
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
