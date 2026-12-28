<?php

namespace App\Http\Resources;

use App\Values\TaggedItems;
use Illuminate\Http\Resources\Json\JsonResource;

class TaggedItemsResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        'songs' => [
            SongResource::JSON_STRUCTURE,
        ],
        'albums' => [
            AlbumResource::JSON_STRUCTURE,
        ],
        'artists' => [
            ArtistResource::JSON_STRUCTURE,
        ],
    ];

    public function __construct(
        private readonly TaggedItems $items,
    ) {
        parent::__construct($items);
    }

    /** @inheritdoc */
    public function toArray($request): array
    {
        return [
            'songs' => SongResource::collection($this->items->songs),
            'albums' => AlbumResource::collection($this->items->albums),
            'artists' => ArtistResource::collection($this->items->artists),
        ];
    }
}
