<?php

namespace App\Values\Ticketmaster;

use Illuminate\Support\Collection;

final readonly class NearbyEventSearchResult
{
    /** @param Collection<int, ArtistEvent> $events */
    private function __construct(
        public Collection $events,
        public bool $checking,
    ) {}

    /** @param Collection<int, ArtistEvent> $events */
    public static function make(Collection $events, bool $checking): self
    {
        return new self(events: $events, checking: $checking);
    }
}
