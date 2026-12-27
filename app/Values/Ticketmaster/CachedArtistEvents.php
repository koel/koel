<?php

namespace App\Values\Ticketmaster;

use Carbon\CarbonInterface;
use Illuminate\Support\Collection;

final readonly class CachedArtistEvents
{
    /** @param Collection<int, TicketmasterEvent> $events */
    private function __construct(
        public Collection $events,
        public ?CarbonInterface $fetchedAt,
    ) {}

    /** @param Collection<int, TicketmasterEvent> $events */
    public static function make(Collection $events): self
    {
        return new self(events: $events, fetchedAt: now()->toImmutable());
    }

    public static function makeFailed(): self
    {
        return new self(events: collect(), fetchedAt: null);
    }

    public function isStale(): bool
    {
        return !$this->fetchedAt || $this->fetchedAt->addDay()->isPast();
    }
}
