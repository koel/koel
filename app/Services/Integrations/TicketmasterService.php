<?php

namespace App\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use App\Facades\License;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Http\Integrations\Ticketmaster\Requests\EventSearchRequest;
use App\Http\Integrations\Ticketmaster\TicketmasterConnector;
use App\Models\Artist;
use App\Services\Geolocation\Contracts\GeolocationService;
use App\Values\Ticketmaster\ArtistEventSearchResult;
use App\Values\Ticketmaster\CachedArtistEvents;
use App\Values\Ticketmaster\TicketmasterAttraction;
use App\Values\Ticketmaster\TicketmasterEvent;
use Illuminate\Container\Attributes\Config;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Str;
use Throwable;

class TicketmasterService
{
    public function __construct(
        private readonly TicketmasterConnector $connector,
        private readonly GeolocationService $geolocator,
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

    public function resolveCountryCode(string $ip): string
    {
        return $this->geolocator->getCountryCodeFromIp($ip) ?: $this->defaultCountryCode;
    }

    public static function getCachedEvents(string $artistName, ?string $countryCode): ?CachedArtistEvents
    {
        return Cache::get(self::eventsCacheKey($artistName, $countryCode));
    }

    /** @return Collection<int, TicketmasterEvent> */
    public function fetchAndCacheEvents(string $artistName, ?string $countryCode): Collection
    {
        $attractionId = $this->getAttractionIdForArtist($artistName);

        $events = $attractionId
            ? $this->connector->send(new EventSearchRequest($attractionId, $countryCode))->dto()
            : collect();

        Cache::put(
            self::eventsCacheKey($artistName, $countryCode),
            CachedArtistEvents::make($events),
            now()->addWeek(),
        );

        return $events;
    }

    public static function cacheFailedLookup(string $artistName, ?string $countryCode): void
    {
        Cache::add(self::eventsCacheKey($artistName, $countryCode), CachedArtistEvents::makeFailed(), now()->addWeek());
    }

    private static function eventsCacheKey(string $artistName, ?string $countryCode): string
    {
        return cache_key('Ticketmaster artist events', $artistName, $countryCode ?: 'any country');
    }

    /** @return Collection<int, TicketmasterEvent> */
    private function searchEvents(string $artistName, ?string $countryCode): Collection
    {
        $cached = self::getCachedEvents($artistName, $countryCode);

        if ($cached && !$cached->isStale()) {
            return $cached->events;
        }

        return rescue(
            fn (): Collection => $this->fetchAndCacheEvents($artistName, $countryCode),
            ($cached->events ?? collect())->reject(
                static fn (TicketmasterEvent $event): bool => (bool) $event->startsAt()?->endOfDay()->isPast(),
            ),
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
