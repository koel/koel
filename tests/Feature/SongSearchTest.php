<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\SongResource;
use App\Models\Song;
use App\Models\Tag;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class SongSearchTest extends TestCase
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
        Song::factory()->for($user, 'owner')->state(['title' => 'Foo Song'])->createMany(2);

        $this->getAs('api/search/songs?q=foo', $user)->assertJsonStructure([0 => SongResource::JSON_STRUCTURE]);
    }

    #[Test]
    public function listTaggedSongsFirstAndOnce(): void
    {
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne(['title' => 'Chill Out']);
        $tagged = Song::factory()->for($user, 'owner')->createOne(['title' => 'Alpha']);
        Tag::factory()->for($user)->createOne(['name' => 'Chill'])->songs()->attach([$song->id, $tagged->id]);

        $this->getAs('api/search/songs?q=chill', $user)->assertJsonPath('*.id', [$tagged->id, $song->id]);
    }
}
