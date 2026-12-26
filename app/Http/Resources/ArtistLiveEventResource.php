<?php

namespace App\Http\Resources;

use App\Values\Ticketmaster\ArtistEvent;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

class ArtistLiveEventResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        ...LiveEventResource::JSON_STRUCTURE,
        'artist' => [
            'id',
            'name',
        ],
    ];

    public function __construct(
        private readonly ArtistEvent $artistEvent,
    ) {
        parent::__construct($artistEvent);
    }

    /** @inheritdoc */
    public function toArray(Request $request): array
    {
        return [
            ...LiveEventResource::make($this->artistEvent->event)->toArray($request),
            'artist' => [
                'id' => $this->artistEvent->artist->id,
                'name' => $this->artistEvent->artist->name,
            ],
        ];
    }
}
