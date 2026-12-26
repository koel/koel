<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Integrations;

use App\Http\Integrations\IPinfo\Requests\GetLiteDataRequest;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Http\Integrations\Ticketmaster\Requests\EventSearchRequest;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Interaction;
use App\Models\Song;
use App\Models\User;
use App\Services\Integrations\TicketmasterRateLimiter;
use App\Services\Integrations\TicketmasterService;
use App\Values\Ticketmaster\ArtistEvent;
use App\Values\Ticketmaster\TicketmasterEvent;
use App\Values\Ticketmaster\TicketmasterVenue;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\File;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Http\PendingRequest;
use Saloon\Laravel\Facades\Saloon;
use Tests\TestCase;

use function Tests\create_user;
use function Tests\test_path;

class TicketmasterServiceTest extends TestCase
{
    private TicketmasterService $service;

    public function setUp(): void
    {
        parent::setUp();

        config(['koel.services.ticketmaster.key' => 'tm-key']);
        config(['koel.services.ipinfo.token' => 'ipinfo-token']);

        $this->service = app(TicketmasterService::class);
    }

    #[Test]
    public function searchEventForArtist(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => static function (PendingRequest $request) {
                self::assertEqualsCanonicalizing(
                    [
                        'keyword' => 'Slayer',
                        'size' => 5,
                        'classificationName' => ['Music'],
                        'apikey' => 'tm-key',
                    ],
                    $request->query()->all(),
                );

                $attractionSearchJson = File::json(test_path('fixtures/ticketmaster/attraction-search.json'));

                return MockResponse::make(body: $attractionSearchJson);
            },
            EventSearchRequest::class => static function (PendingRequest $request) {
                self::assertEqualsCanonicalizing(
                    [
                        'attractionId' => 'slayer-id-1234567890',
                        'countryCode' => 'DE',
                        'classificationName' => ['Music'],
                        'sort' => 'date,asc',
                        'apikey' => 'tm-key',
                    ],
                    $request->query()->all(),
                );

                $eventSearchJson = File::json(test_path('fixtures/ticketmaster/event-search.json'));

                return MockResponse::make(body: $eventSearchJson);
            },
            GetLiteDataRequest::class => static function (PendingRequest $request) {
                self::assertSame('https://api.ipinfo.io/lite/84.124.22.13', $request->getUrl());
                self::assertSame('ipinfo-token', $request->query()->get('token'));

                $liteDataJson = File::json(test_path('fixtures/ipinfo/lite-data.json'));

                return MockResponse::make(body: $liteDataJson);
            },
        ]);
        $artist = Artist::factory()->createOne([
            'name' => 'Slayer',
        ]);

        $result = $this->service->searchEventForArtist($artist, '84.124.22.13');

        self::assertCount(2, $result->events);
        self::assertTrue($result->nearby);
    }

    #[Test]
    public function searchEventsWorldwideWhenThereAreNoneNearby(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: File::json(test_path(
                'fixtures/ticketmaster/attraction-search.json',
            ))),
            EventSearchRequest::class => static fn (PendingRequest $request) => (
                $request->query()->get('countryCode')
                    ? MockResponse::make(body: ['page' => ['totalElements' => 0]])
                    : MockResponse::make(body: File::json(test_path('fixtures/ticketmaster/event-search.json')))
            ),
            GetLiteDataRequest::class => MockResponse::make(body: File::json(test_path(
                'fixtures/ipinfo/lite-data.json',
            ))),
        ]);

        $artist = Artist::factory()->createOne(['name' => 'Slayer']);

        $result = $this->service->searchEventForArtist($artist, '84.124.22.13');

        self::assertCount(2, $result->events);
        self::assertFalse($result->nearby);
    }

    #[Test]
    public function searchEventsCached(): void
    {
        Saloon::fake([]);

        $event = TicketmasterEvent::make(
            id: '1234567890',
            name: 'Slayer',
            url: 'https://www.ticketmaster.com/event/1234567890',
            image: 'https://www.ticketmaster.com/image/1234567890',
            start: now()->addWeek()->format('D, j M Y, H:i'),
            end: now()->addWeek()->addDay()->format('D, j M Y, H:i'),
            venue: TicketmasterVenue::make(
                name: 'Sample Venue',
                url: 'https://www.ticketmaster.com/venue/1234567890',
                city: 'Sample City',
            ),
        );

        $events = collect([$event]);

        Cache::put(cache_key('Ticketmaster events', 'Coolio', 'BR'), $events, now()->addDay());
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'BR', now()->addDay());

        $artist = Artist::factory()->createOne(['name' => 'Coolio']);

        self::assertSame($events, $this->service->searchEventForArtist($artist, '84.124.22.13')->events);
        Saloon::assertNothingSent();
    }

    /** @return array<string, array{string}> */
    public static function provideNonStandardArtistNames(): array
    {
        return [
            'Various Artists' => [Artist::VARIOUS_NAME],
            'Unknown Artist' => [Artist::UNKNOWN_NAME],
        ];
    }

    #[Test]
    #[DataProvider('provideNonStandardArtistNames')]
    public function skipNonStandardArtists(string $name): void
    {
        Saloon::fake([]);

        $artist = Artist::factory()->createOne(['name' => $name]);

        self::assertEmpty($this->service->searchEventForArtist($artist, '84.124.22.13')->events);
        Saloon::assertNothingSent();
    }

    #[Test]
    public function searchTicketmasterOnceForAnArtistItDoesNotKnow(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: ['_embedded' => ['attractions' => []]]),
        ]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $artist = Artist::factory()->createOne(['name' => 'Nobody Knows Us']);

        $this->service->searchEventForArtist($artist, '84.124.22.13');

        Saloon::assertSentCount(1);
    }

    #[Test]
    public function retryAnArtistAfterTicketmasterCallsResume(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: File::json(test_path(
                'fixtures/ticketmaster/attraction-search.json',
            ))),
            EventSearchRequest::class => MockResponse::make(body: File::json(test_path(
                'fixtures/ticketmaster/event-search.json',
            ))),
        ]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addWeek());
        app(TicketmasterRateLimiter::class)->pauseUntil(now()->addHour());
        $artist = Artist::factory()->createOne(['name' => 'Slayer']);

        self::assertEmpty($this->service->searchEventForArtist($artist, '84.124.22.13')->events);
        Saloon::assertNothingSent();

        $this->travel(2)->hours();

        self::assertCount(2, $this->service->searchEventForArtist($artist, '84.124.22.13')->events);
    }

    #[Test]
    public function getUpcomingNearbyEventsForUserSoonestFirstWithoutDuplicates(): void
    {
        Saloon::fake([]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());

        $user = create_user();
        $mostPlayed = self::createPlayedArtist($user, 'Slayer', playCount: 3);
        $lessPlayed = self::createPlayedArtist($user, 'Anthrax', playCount: 1);
        $sharedEvent = self::makeEvent('festival', daysFromNow: 2);

        self::cacheEvents('Slayer', 'DE', [
            $sharedEvent,
            self::makeEvent('slayer-past', daysFromNow: -1),
            self::makeEvent('slayer-1', daysFromNow: 9),
            self::makeEvent('slayer-2', daysFromNow: 1),
            self::makeEvent('slayer-3', daysFromNow: 7),
        ]);
        self::cacheEvents('Anthrax', 'DE', [
            $sharedEvent,
            self::makeEvent('anthrax-1', daysFromNow: 3),
            self::makeEvent('anthrax-2', daysFromNow: 8),
            self::makeEvent('anthrax-3', daysFromNow: 5),
            self::makeEvent('anthrax-4', daysFromNow: 4),
        ]);

        $events = $this->service->getNearbyEventsForUser($user, '84.124.22.13');

        self::assertSame(
            ['slayer-2', 'festival', 'anthrax-1', 'anthrax-4', 'anthrax-3', 'slayer-3'],
            $events->map(static fn (ArtistEvent $artistEvent): string => $artistEvent->event->id)->all(),
        );
        self::assertTrue($events->get(1)->artist->is($mostPlayed));
        self::assertTrue($events->get(2)->artist->is($lessPlayed));
        Saloon::assertNothingSent();
    }

    #[Test]
    public function skipLocatingAUserWhoHasPlayedNothing(): void
    {
        Saloon::fake([]);

        self::assertEmpty($this->service->getNearbyEventsForUser(create_user(), '84.124.22.13'));
        Saloon::assertNothingSent();
    }

    #[Test]
    public function searchAtMostFiveUncachedArtistsForNearbyEvents(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: ['_embedded' => ['attractions' => []]]),
        ]);
        Cache::put(cache_key('IP to country code', '84.124.22.13'), 'DE', now()->addDay());
        $this->mock(TicketmasterRateLimiter::class)->allows('takeCallSlot');

        $user = create_user();

        for ($i = 1; $i <= 7; $i++) {
            self::createPlayedArtist($user, "Artist $i", playCount: $i);
        }

        app(TicketmasterService::class)->getNearbyEventsForUser($user, '84.124.22.13');

        Saloon::assertSentCount(5);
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
        Cache::put(cache_key('Ticketmaster events', $artistName, $countryCode), collect($events), now()->addDay());
    }
}
