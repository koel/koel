<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus\MediaBrowser;

use App\Http\Resources\SongFileResource;
use App\Models\Folder;
use App\Models\Setting;
use App\Models\Song;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Support\Arr;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

class FetchFolderSongsTest extends PlusTestCase
{
    public function setUp(): void
    {
        parent::setUp();

        Setting::set('media_path', '/var/media');
    }

    #[Test]
    public function fetchSongsInFolderWithAValidPath(): void
    {
        $folder = Folder::factory()->createOne(['path' => 'foo']);
        $subfolder = Folder::factory()->for($folder, 'parent')->createOne(['path' => 'foo/bar']);

        /** @var Collection $songs */
        $songs = Song::factory()->for($folder)->count(2)->create();

        // create songs in the subfolder, which should not be returned
        Song::factory()->for($subfolder)->createOne();

        $response = $this->getAs('api/songs/in-folder?folder=' . $folder->id);

        $response->assertJsonStructure([0 => SongFileResource::JSON_STRUCTURE]);
        self::assertEqualsCanonicalizing($songs->pluck('id')->all(), $response->json('*.id'));
    }

    #[Test]
    public function fetchSongsInFolderWithEmptyPath(): void
    {
        /** @var Collection $songs */
        $songs = Song::factory()->createMany(2);

        $folder = Folder::factory()->createOne(['path' => 'foo']);

        // create songs in the folder, which should not be returned
        Song::factory()->for($folder)->createOne();

        $response = $this->getAs('api/songs/in-folder?folder=');

        $response->assertJsonStructure([0 => SongFileResource::JSON_STRUCTURE]);
        self::assertEqualsCanonicalizing($songs->pluck('id')->all(), Arr::pluck($response->json(), 'id'));

        $response = $this->getAs('api/songs/in-folder');

        $response->assertJsonStructure([0 => SongFileResource::JSON_STRUCTURE]);
        self::assertEqualsCanonicalizing($songs->pluck('id')->all(), $response->json('*.id'));
    }

    #[Test]
    public function doesNotFetchPrivateSongsFromOtherUsers(): void
    {
        /** @var Collection $songs */
        $songs = Song::factory()->createMany(2);

        Song::factory()->createOne(['is_public' => false]);

        $response = $this->getAs('api/songs/in-folder?folder=');

        $response->assertJsonStructure([0 => SongFileResource::JSON_STRUCTURE]);
        self::assertEqualsCanonicalizing($songs->pluck('id')->all(), $response->json('*.id'));
    }
}
