<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Http\Resources\ArtistLiveEventResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Interaction;
use App\Models\Song;
use App\Values\Ticketmaster\TicketmasterEvent;
use App\Values\Ticketmaster\TicketmasterVenue;
use Illuminate\Support\Facades\Cache;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Laravel\Facades\Saloon;
use Tests\PlusTestCase;

use function Tests\create_user;

class NearbyEventTest extends PlusTestCase
{
    #[Test]
    public function getNearbyEvents(): void
    {
        config(['koel.services.ticketmaster.key' => 'tm-key']);
        config(['koel.services.ipinfo.token' => 'ipinfo-token']);
        Saloon::fake([]);

        $user = create_user();
        $artist = Artist::factory()->for($user)->createOne(['name' => 'Slayer']);
        $song = Song::factory()->for(Album::factory()->for($user)->for($artist))->createOne();
        Interaction::factory()->for($user)->for($song)->createOne(['play_count' => 3]);

        $event = TicketmasterEvent::make(
            id: '1234567890',
            name: 'Slayer',
            url: 'https://www.ticketmaster.com/event/1234567890',
            image: 'https://www.ticketmaster.com/image/1234567890',
            start: now()->addWeek()->format('D, j M Y, H:i'),
            end: null,
            venue: TicketmasterVenue::make(
                name: 'Sample Venue',
                url: 'https://www.ticketmaster.com/venue/1234567890',
                city: 'Sample City',
            ),
        );

        Cache::put(cache_key('Ticketmaster events', 'Slayer', 'DE'), collect([$event]), now()->addDay());
        Cache::forever(cache_key('IP to country code', '127.0.0.1'), 'DE');

        $this
            ->getAs('api/nearby-events', $user)
            ->assertOk()
            ->assertJsonStructure(['*' => ArtistLiveEventResource::JSON_STRUCTURE])
            ->assertJsonPath('0.artist.id', $artist->id);
    }

    #[Test]
    public function notFoundWithoutTicketmaster(): void
    {
        config(['koel.services.ticketmaster.key' => null]);

        $this->getAs('api/nearby-events')->assertNotFound();
    }
}
