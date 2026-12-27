<?php

namespace App\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use App\Jobs\FetchNearbyEventsJob;
use App\Models\Artist;
use App\Models\User;
use App\Repositories\ArtistRepository;
use App\Values\Ticketmaster\ArtistEvent;
use App\Values\Ticketmaster\CachedArtistEvents;
use App\Values\Ticketmaster\NearbyEventSearchResult;
use App\Values\Ticketmaster\TicketmasterEvent;
use Illuminate\Container\Attributes\Config;
use Illuminate\Support\Collection;
use Throwable;

class NearbyEventService
{
    private const int ARTIST_COUNT = 25;
    private const int EVENT_LIMIT = 6;
    private const int LOOKUP_LIMIT_WITHOUT_QUEUE = 5;

    public function __construct(
        private readonly TicketmasterService $ticketmasterService,
        private readonly TicketmasterRateLimiter $rateLimiter,
        private readonly ArtistRepository $artistRepository,
        #[Config('queue.default')]
        private readonly string $queueConnection = 'sync',
    ) {}

    public function getNearbyEventsForUser(User $user, string $ip): NearbyEventSearchResult
    {
        $artists = $this->artistRepository->getMostPlayed(self::ARTIST_COUNT, $user);

        if ($artists->isEmpty()) {
            return NearbyEventSearchResult::make(collect(), checking: false);
        }

        $countryCode = $this->ticketmasterService->resolveCountryCode($ip);
        $cachedEvents = self::getCachedEventsForArtists($artists, $countryCode);

        $canFetch = !$this->rateLimiter->refusesCalls();

        if (
            $canFetch
            && collect($cachedEvents)->contains(
                static fn (?CachedArtistEvents $cached): bool => !$cached || $cached->isStale(),
            )
        ) {
            $this->queueNearbyEventsFetch($user, $countryCode);
        }

        $events = $artists
            ->flatMap(static fn (Artist $artist): Collection => ($cachedEvents[$artist->id]->events ?? collect())->map(
                static fn (TicketmasterEvent $event): ArtistEvent => ArtistEvent::make($artist, $event),
            ))
            ->filter(
                static fn (ArtistEvent $artistEvent): bool => (bool) $artistEvent
                    ->event
                    ->startsAt()
                    ?->endOfDay()
                    ->isFuture(),
            )
            ->sortBy(static fn (ArtistEvent $artistEvent): int => $artistEvent->event->startsAt()->getTimestamp())
            ->unique(static fn (ArtistEvent $artistEvent): string => $artistEvent->artist->id)
            ->unique(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)
            ->take(self::EVENT_LIMIT)
            ->values();

        return NearbyEventSearchResult::make($events, checking: $canFetch && in_array(null, $cachedEvents, true));
    }

    public function fetchNearbyEventsForUser(User $user, string $countryCode): void
    {
        $artists = $this->artistRepository->getMostPlayed(self::ARTIST_COUNT, $user);
        $cachedEvents = self::getCachedEventsForArtists($artists, $countryCode);

        $missingArtists = $artists->filter(static fn (Artist $artist): bool => !$cachedEvents[$artist->id]);
        $staleArtists = $artists->filter(
            static fn (Artist $artist): bool => (bool) $cachedEvents[$artist->id]?->isStale(),
        );

        $artistsToLookUp = $missingArtists->concat($staleArtists);

        if ($this->queueConnection === 'sync') {
            $artistsToLookUp = $artistsToLookUp->take(self::LOOKUP_LIMIT_WITHOUT_QUEUE);
        }

        $this->rateLimiter->waitForCallSlots(function () use ($artistsToLookUp, $countryCode): void {
            foreach ($artistsToLookUp as $artist) {
                try {
                    $this->ticketmasterService->fetchAndCacheEvents($artist->name, $countryCode);
                } catch (TicketmasterBusyException) {
                    return;
                } catch (Throwable $e) {
                    report($e);
                    TicketmasterService::cacheFailedLookup($artist->name, $countryCode);
                }
            }
        });
    }

    /**
     * @param Collection<int, Artist> $artists
     *
     * @return array<string, CachedArtistEvents|null>
     */
    private static function getCachedEventsForArtists(Collection $artists, string $countryCode): array
    {
        $cachedEvents = [];

        foreach ($artists as $artist) {
            $cachedEvents[$artist->id] = TicketmasterService::getCachedEvents($artist->name, $countryCode);
        }

        return $cachedEvents;
    }

    private function queueNearbyEventsFetch(User $user, string $countryCode): void
    {
        $pendingDispatch = dispatch(new FetchNearbyEventsJob($user, $countryCode));

        if ($this->queueConnection === 'sync') {
            $pendingDispatch->afterResponse();
        }
    }
}
