<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Http\Integrations\IPinfo\Requests\GetLiteDataRequest;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Http\Integrations\Ticketmaster\Requests\EventSearchRequest;
use App\Http\Resources\LiveEventResource;
use App\Models\Artist;
use App\Values\Ticketmaster\CachedArtistEvents;
use App\Values\Ticketmaster\TicketmasterEvent;
use App\Values\Ticketmaster\TicketmasterVenue;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\File;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Laravel\Facades\Saloon;
use Tests\PlusTestCase;

use function Tests\test_path;

class ArtistEventTest extends PlusTestCase
{
    public function setUp(): void
    {
        parent::setUp();

        config(['koel.services.ticketmaster.key' => 'tm-key']);
        config(['koel.services.ipinfo.token' => 'ipinfo-token']);
    }

    #[Test]
    public function getEvents(): void
    {
        $attractionSearchJson = File::json(test_path('fixtures/ticketmaster/attraction-search.json'));
        $eventSearchJson = File::json(test_path('fixtures/ticketmaster/event-search.json'));
        $liteDataJson = File::json(test_path('fixtures/ipinfo/lite-data.json'));

        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(body: $attractionSearchJson),
            EventSearchRequest::class => MockResponse::make(body: $eventSearchJson),
            GetLiteDataRequest::class => MockResponse::make(body: $liteDataJson),
        ]);
        $artist = Artist::factory()->createOne([
            'name' => 'Slayer',
        ]);

        $this
            ->getAs("api/artists/{$artist->id}/events", $artist->user)
            ->assertOk()
            ->assertJsonStructure(['events' => ['*' => LiveEventResource::JSON_STRUCTURE], 'nearby'])
            ->assertJsonCount(2, 'events');
    }

    #[Test]
    public function getEventsFromCache(): void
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

        Cache::put(
            cache_key('Ticketmaster artist events', 'Slayer', 'DE'),
            CachedArtistEvents::make(collect([$event])),
            now()->addWeek(),
        );
        Cache::forever(cache_key('IP to country code', '127.0.0.1'), 'DE');
        $artist = Artist::factory()->createOne([
            'name' => 'Slayer',
        ]);

        $this
            ->getAs("api/artists/{$artist->id}/events", $artist->user)
            ->assertOk()
            ->assertJsonStructure(['events' => ['*' => LiveEventResource::JSON_STRUCTURE], 'nearby'])
            ->assertJsonCount(1, 'events');

        Saloon::assertNothingSent();
    }
}
