<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\AlbumResource;
use App\Http\Resources\ArtistResource;
use App\Http\Resources\PodcastResource;
use App\Http\Resources\SongResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Podcast;
use App\Models\RadioStation;
use App\Models\Song;
use App\Models\Tag;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class ExcerptSearchTest extends TestCase
{
    public function setUp(): void
    {
        parent::setUp();

        config()->set('scout.driver', 'collection');
    }

    protected function tearDown(): void
    {
        config()->set('scout.driver', null);

        parent::tearDown();
    }

    #[Test]
    public function search(): void
    {
        $user = create_user();
        Song::factory()->for($user, 'owner')->createOne(['title' => 'Foo Song']);
        Song::factory()->createOne();

        Artist::factory()->for($user)->createOne(['name' => 'Foo Fighters']);
        Artist::factory()->createOne();

        Album::factory()->for($user)->createOne(['name' => 'Foo Number Five']);
        Album::factory()->createOne();

        Podcast::factory()->hasAttached($user, relationship: 'subscribers')->createOne(['title' => 'Foo Podcast']);

        $this->getAs('api/search?q=foo', $user)->assertJsonStructure([
            'songs' => [0 => SongResource::JSON_STRUCTURE],
            'podcasts' => [0 => PodcastResource::JSON_STRUCTURE],
            'artists' => [0 => ArtistResource::JSON_STRUCTURE],
            'albums' => [0 => AlbumResource::JSON_STRUCTURE],
        ]);
    }

    #[Test]
    public function findWhatCarriesTheUsersTagsByName(): void
    {
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne(['title' => 'Alpha']);
        $album = Album::factory()->for($user)->createOne(['name' => 'Bravo']);
        $artist = Artist::factory()->for($user)->createOne(['name' => 'Charlie']);
        $podcast = Podcast::factory()->hasAttached($user, relationship: 'subscribers')->createOne(['title' => 'Delta']);
        $station = RadioStation::factory()->for($user)->createOne(['name' => 'Echo']);

        $tag = Tag::factory()->for($user)->createOne(['name' => 'Road Trip']);
        $tag->songs()->attach($song);
        $tag->albums()->attach($album);
        $tag->artists()->attach($artist);
        $tag->podcasts()->attach($podcast);
        $tag->radioStations()->attach($station);

        Tag::factory()->createOne(['name' => 'Road Trip'])->albums()->attach(Album::factory()->for($user)->createOne());

        $this
            ->getAs('api/search?q=road', $user)
            ->assertJsonPath('songs.*.id', [$song->id])
            ->assertJsonPath('albums.*.id', [$album->id])
            ->assertJsonPath('artists.*.id', [$artist->id])
            ->assertJsonPath('podcasts.*.id', [$podcast->id])
            ->assertJsonPath('radio_stations.*.id', [$station->id]);
    }

    #[Test]
    public function listTaggedSongsFirstAndOnce(): void
    {
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne(['title' => 'Chill Out']);
        $tagged = Song::factory()->for($user, 'owner')->createOne(['title' => 'Alpha']);
        $untagged = Song::factory()->for($user, 'owner')->createOne(['title' => 'Chill Pill']);
        Tag::factory()->for($user)->createOne(['name' => 'Chill'])->songs()->attach([$song->id, $tagged->id]);

        $this->getAs('api/search?q=chill', $user)->assertJsonPath('songs.*.id', [
            $tagged->id,
            $song->id,
            $untagged->id,
        ]);
    }

    #[Test]
    public function preferTheTagsThatMatchBest(): void
    {
        $user = create_user();

        foreach ([
            'Hard Rock' => 'Alpha',
            'Rocket' => 'Bravo',
            'rock' => 'Charlie',
            'Rockabilly' => 'Delta',
        ] as $tag => $title) {
            Tag::factory()
                ->for($user)
                ->createOne(['name' => $tag])
                ->songs()
                ->attach(Song::factory()->for($user, 'owner')->createOne(['title' => $title]));
        }

        $this->getAs('api/search?q=Rock', $user)->assertJsonPath('songs.*.title', ['Bravo', 'Charlie', 'Delta']);
    }
}
