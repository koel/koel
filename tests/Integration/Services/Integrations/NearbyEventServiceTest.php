<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Jobs\FetchNearbyEventsJob;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Interaction;
use App\Models\Song;
use App\Models\User;
use App\Services\Integrations\NearbyEventService;
use App\Services\Integrations\TicketmasterRateLimiter;
use App\Values\Ticketmaster\ArtistEvent;
use App\Values\Ticketmaster\CachedArtistEvents;
use App\Values\Ticketmaster\TicketmasterEvent;
use App\Values\Ticketmaster\TicketmasterVenue;
use Closure;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Bus;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Exceptions;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Http\PendingRequest;
use Saloon\Laravel\Facades\Saloon;
use Tests\TestCase;

use function Tests\create_user;

class NearbyEventServiceTest extends TestCase
{
    private NearbyEventService $service;

    public function setUp(): void
    {
        parent::setUp();

        config(['koel.services.ticketmaster.key' => 'tm-key']);
        config(['koel.services.ipinfo.token' => 'ipinfo-token']);

        $this->service = app(NearbyEventService::class);
    }

    #[Test]
    public function getUpcomingNearbyEventsForUserSoonestFirstWithoutDuplicates(): void
    {
        Bus::fake();
        Saloon::fake([]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        $mostPlayed = self::createPlayedArtist($user, 'Slayer', playCount: 3);
        $lessPlayed = self::createPlayedArtist($user, 'Anthrax', playCount: 1);
        $sharedEvent = self::makeEvent('festival', daysFromNow: 2);

        self::cacheEvents('Slayer', 'DE', [
            $sharedEvent,
            self::makeEvent('slayer-past', daysFromNow: -1),
        ]);
        self::cacheEvents('Anthrax', 'DE', [
            $sharedEvent,
            self::makeEvent('anthrax-1', daysFromNow: 1),
        ]);

        $result = $this->service->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertSame(
            ['anthrax-1', 'festival'],
            $result->events->map(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)->all(),
        );
        self::assertTrue($result->events->get(0)->artist->is($lessPlayed));
        self::assertTrue($result->events->get(1)->artist->is($mostPlayed));
        self::assertFalse($result->checking);
        Saloon::assertNothingSent();
        Bus::assertNothingDispatched();
    }

    #[Test]
    public function showOnlyTheSoonestEventOfAnArtist(): void
    {
        Bus::fake();
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);

        self::cacheEvents('Slayer', 'DE', [
            self::makeEvent('slayer-1', daysFromNow: 9),
            self::makeEvent('slayer-2', daysFromNow: 1),
            self::makeEvent('slayer-3', daysFromNow: 7),
        ]);

        $result = $this->service->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertSame(
            ['slayer-2'],
            $result->events->map(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)->all(),
        );
    }

    #[Test]
    public function showASharedEventUnderAnotherArtistWhenItsFirstArtistPlaysSooner(): void
    {
        Bus::fake();
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        $mostPlayed = self::createPlayedArtist($user, 'Slayer', playCount: 3);
        $lessPlayed = self::createPlayedArtist($user, 'Anthrax', playCount: 1);
        $sharedEvent = self::makeEvent('festival', daysFromNow: 5);

        self::cacheEvents('Slayer', 'DE', [$sharedEvent, self::makeEvent('slayer-1', daysFromNow: 2)]);
        self::cacheEvents('Anthrax', 'DE', [$sharedEvent]);

        $result = $this->service->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertSame(
            ['slayer-1', 'festival'],
            $result->events->map(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)->all(),
        );
        self::assertTrue($result->events->get(0)->artist->is($mostPlayed));
        self::assertTrue($result->events->get(1)->artist->is($lessPlayed));
    }

    #[Test]
    public function skipLocatingAUserWhoHasPlayedNothing(): void
    {
        Saloon::fake([]);

        self::assertEmpty($this->service->getNearbyEventsForUser(create_user(), '84.124.22.13')->events);
        Saloon::assertNothingSent();
    }

    #[Test]
    public function queueALookupWhileSomeArtistsAreNotCached(): void
    {
        config(['queue.default' => 'database']);
        Bus::fake();
        Saloon::fake([]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);
        self::createPlayedArtist($user, 'Anthrax', playCount: 1);
        self::cacheEvents('Slayer', 'DE', [self::makeEvent('slayer-1', daysFromNow: 1)]);

        $result = app(NearbyEventService::class)->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertCount(1, $result->events);
        self::assertTrue($result->checking);
        Saloon::assertNothingSent();
        Bus::assertDispatched(FetchNearbyEventsJob::class);
    }

    #[Test]
    public function stopCheckingWhileTicketmasterRefusesCalls(): void
    {
        Bus::fake();
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());
        app(TicketmasterRateLimiter::class)->pauseUntil(now()->addHour());

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);

        self::assertFalse(app(NearbyEventService::class)->getNearbyEventsForUser($user, '84.124.22.13')->checking);
        Bus::assertNothingDispatched();
    }

    #[Test]
    public function queueARefreshOfStaleEventsAfterTheResponseWithoutAQueue(): void
    {
        config(['queue.default' => 'sync']);
        Bus::fake();
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);
        $this->cacheStaleEvents('Slayer', 'DE', [self::makeEvent('slayer-1', daysFromNow: 1)]);

        $result = app(NearbyEventService::class)->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertCount(1, $result->events);
        self::assertFalse($result->checking);
        Bus::assertDispatchedAfterResponse(FetchNearbyEventsJob::class);
    }

    #[Test]
    public function fetchMissingArtistsFirstThenStaleOnesMostPlayedFirst(): void
    {
        $searched = [];

        Saloon::fake([
            AttractionSearchRequest::class => static function (PendingRequest $request) use (&$searched): MockResponse {
                $searched[] = $request->query()->get('keyword');

                return MockResponse::make(body: ['_embedded' => ['attractions' => []]]);
            },
        ]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        self::createPlayedArtist($user, 'Fresh', playCount: 5);
        self::createPlayedArtist($user, 'Stale', playCount: 4);
        self::createPlayedArtist($user, 'Missing More', playCount: 3);
        self::createPlayedArtist($user, 'Missing Less', playCount: 2);
        self::cacheEvents('Fresh', 'DE', []);
        $this->cacheStaleEvents('Stale', 'DE', []);

        $this->service->fetchNearbyEventsForUser($user, 'DE');

        self::assertSame(['Missing More', 'Missing Less', 'Stale'], $searched);
        self::assertFalse($this->service->getNearbyEventsForUser($user, '84.124.22.13')->checking);
    }

    #[Test]
    public function lookUpAFewArtistsPerRunWithoutAQueue(): void
    {
        config(['queue.default' => 'sync']);
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: ['_embedded' => ['attractions' => []]]),
        ]);

        $user = create_user();

        foreach (range(1, 7) as $playCount) {
            self::createPlayedArtist($user, "Artist $playCount", playCount: $playCount);
        }

        app(NearbyEventService::class)->fetchNearbyEventsForUser($user, 'DE');

        Saloon::assertSentCount(5);
    }

    #[Test]
    public function stopFetchingNearbyEventsWhenTicketmasterIsBusy(): void
    {
        Saloon::fake([]);
        $limiter = $this->mock(TicketmasterRateLimiter::class);
        $limiter->allows('waitForCallSlots')->andReturnUsing(static fn (Closure $callback): mixed => $callback());
        $limiter->expects('takeCallSlot')->once()->andThrow(TicketmasterBusyException::create());

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);
        self::createPlayedArtist($user, 'Anthrax', playCount: 1);

        app(NearbyEventService::class)->fetchNearbyEventsForUser($user, 'DE');
    }

    #[Test]
    public function reportAFailedLookupAndStopCheckingTheArtist(): void
    {
        Bus::fake();
        Exceptions::fake();
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(status: Response::HTTP_INTERNAL_SERVER_ERROR),
        ]);

        $user = create_user();
        self::createPlayedArtist($user, 'Slayer', playCount: 3);
        self::createPlayedArtist($user, 'Anthrax', playCount: 1);

        $this->service->fetchNearbyEventsForUser($user, 'DE');

        Saloon::assertSentCount(2);
        Exceptions::assertReportedCount(2);
        self::assertFalse($this->service->getNearbyEventsForUser($user, '84.124.22.13')->checking);
    }

    private static function createPlayedArtist(User $user, string $name, int $playCount): Artist
    {
        $artist = Artist::factory()->for($user)->createOne(['name' => $name]);
        $album = Album::factory()->for($user)->for($artist)->createOne();
        $song = Song::factory()->for($album)->createOne();

        Interaction::factory()->for($user)->for($song)->createOne(['play_count' => $playCount]);

        return $artist;
    }

    private static function makeEvent(string $id, int $daysFromNow): TicketmasterEvent
    {
        return TicketmasterEvent::make(
            id: $id,
            name: $id,
            url: "https://www.ticketmaster.com/event/$id",
            image: "https://www.ticketmaster.com/image/$id",
            start: now()->addDays($daysFromNow)->format('D, j M Y, H:i'),
            end: null,
            venue: TicketmasterVenue::make(
                name: 'Sample Venue',
                url: 'https://www.ticketmaster.com/venue',
                city: 'Berlin',
            ),
        );
    }

    /** @param array<int, TicketmasterEvent> $events */
    private static function cacheEvents(string $artistName, string $countryCode, array $events): void
    {
        Cache::put(
            cache_key('Ticketmaster artist events', $artistName, $countryCode),
            CachedArtistEvents::make(collect($events)),
            now()->addWeek(),
        );
    }

    /** @param array<int, TicketmasterEvent> $events */
    private function cacheStaleEvents(string $artistName, string $countryCode, array $events): void
    {
        $this->travelTo(now()->subDays(2), static fn () => self::cacheEvents($artistName, $countryCode, $events));
    }
}
