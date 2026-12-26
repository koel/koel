<?php

namespace App\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use App\Facades\License;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Http\Integrations\Ticketmaster\Requests\EventSearchRequest;
use App\Http\Integrations\Ticketmaster\TicketmasterConnector;
use App\Models\Artist;
use App\Models\User;
use App\Repositories\ArtistRepository;
use App\Services\Geolocation\Contracts\GeolocationService;
use App\Values\Ticketmaster\ArtistEvent;
use App\Values\Ticketmaster\ArtistEventSearchResult;
use App\Values\Ticketmaster\TicketmasterAttraction;
use App\Values\Ticketmaster\TicketmasterEvent;
use Illuminate\Container\Attributes\Config;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Str;
use Throwable;

class TicketmasterService
{
    private const int NEARBY_EVENTS_ARTIST_COUNT = 25;
    private const int NEARBY_EVENTS_UNCACHED_ARTIST_LIMIT = 5;
    private const int NEARBY_EVENTS_LIMIT = 6;

    public function __construct(
        private readonly TicketmasterConnector $connector,
        private readonly GeolocationService $geolocator,
        private readonly ArtistRepository $artistRepository,
        #[Config('koel.services.ticketmaster.default_country_code')]
        private readonly string $defaultCountryCode = '',
    ) {}

    public static function used(): bool
    {
        return License::isPlus() && config('koel.services.ticketmaster.key');
    }

    public function searchEventForArtist(Artist $artist, string $ip): ArtistEventSearchResult
    {
        if (!$artist->is_standard) {
            return ArtistEventSearchResult::make(collect(), nearby: true);
        }

        $countryCode = $this->resolveCountryCode($ip);

        if (!$countryCode) {
            return ArtistEventSearchResult::make($this->searchEvents($artist->name, null), nearby: true);
        }

        $nearbyEvents = $this->searchEvents($artist->name, $countryCode);

        if ($nearbyEvents->isNotEmpty()) {
            return ArtistEventSearchResult::make($nearbyEvents, nearby: true);
        }

        return ArtistEventSearchResult::make($this->searchEvents($artist->name, null), nearby: false);
    }

    /** @return Collection<int, ArtistEvent> */
    public function getNearbyEventsForUser(User $user, string $ip): Collection
    {
        $artists = $this->artistRepository->getMostPlayed(self::NEARBY_EVENTS_ARTIST_COUNT, $user);

        if ($artists->isEmpty()) {
            return collect();
        }

        $countryCode = $this->resolveCountryCode($ip);
        $uncachedArtistsLeft = self::NEARBY_EVENTS_UNCACHED_ARTIST_LIMIT;

        return $artists
            ->flatMap(function (Artist $artist) use ($countryCode, &$uncachedArtistsLeft): Collection {
                if (!Cache::has(self::eventsCacheKey($artist->name, $countryCode))) {
                    if ($uncachedArtistsLeft === 0) {
                        return collect();
                    }

                    $uncachedArtistsLeft--;
                }

                return $this->searchEvents($artist->name, $countryCode)->map(
                    static fn (TicketmasterEvent $event): ArtistEvent => ArtistEvent::make($artist, $event),
                );
            })
            ->filter(
                static fn (ArtistEvent $artistEvent): bool => (bool) $artistEvent
                    ->event
                    ->startsAt()
                    ?->endOfDay()
                    ->isFuture(),
            )
            ->unique(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)
            ->sortBy(static fn (ArtistEvent $artistEvent): int => $artistEvent->event->startsAt()->getTimestamp())
            ->take(self::NEARBY_EVENTS_LIMIT)
            ->values();
    }

    private function resolveCountryCode(string $ip): string
    {
        return $this->geolocator->getCountryCodeFromIp($ip) ?: $this->defaultCountryCode;
    }

    private static function eventsCacheKey(string $artistName, ?string $countryCode): string
    {
        return cache_key('Ticketmaster events', $artistName, $countryCode ?: 'any country');
    }

    /** @return Collection<int, TicketmasterEvent> */
    private function searchEvents(string $artistName, ?string $countryCode): Collection
    {
        return rescue(
            function () use ($artistName, $countryCode) {
                return Cache::remember(
                    self::eventsCacheKey($artistName, $countryCode),
                    now()->addDay(),
                    function () use ($artistName, $countryCode): Collection {
                        $attractionId = $this->getAttractionIdForArtist($artistName);

                        return $attractionId
                            ? $this->connector->send(new EventSearchRequest($attractionId, $countryCode))->dto()
                            : collect();
                    },
                );
            },
            collect(),
            report: static fn (Throwable $e): bool => !$e instanceof TicketmasterBusyException,
        );
    }

    private function getAttractionIdForArtist(string $artistName): ?string
    {
        $attractionId = Cache::remember(
            cache_key('Ticketmaster attraction id', $artistName),
            now()->addMonth(),
            function () use ($artistName): string {
                /** @var Collection<TicketmasterAttraction>|array<array-key, TicketmasterAttraction> $attractions */
                $attractions = $this->connector->send(new AttractionSearchRequest($artistName))->dto();

                $attraction = $attractions->firstWhere(static function (TicketmasterAttraction $attraction) use (
                    $artistName,
                ): bool {
                    return Str::lower($attraction->name) === Str::lower($artistName);
                });

                return $attraction->id ?? '';
            },
        );

        return $attractionId ?: null;
    }
}
