<?php

namespace App\Values\Ticketmaster;

use App\Models\Artist;

final readonly class ArtistEvent
{
    private function __construct(
        public Artist $artist,
        public TicketmasterEvent $event,
    ) {}

    public static function make(Artist $artist, TicketmasterEvent $event): self
    {
        return new self(artist: $artist, event: $event);
    }
}
