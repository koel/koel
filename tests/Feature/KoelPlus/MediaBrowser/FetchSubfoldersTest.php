<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus\MediaBrowser;

use App\Http\Resources\FolderResource;
use App\Models\Folder;
use App\Models\Setting;
use Illuminate\Database\Eloquent\Collection;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

class FetchSubfoldersTest extends PlusTestCase
{
    public function setUp(): void
    {
        parent::setUp();

        Setting::set('media_path', '/var/media');
    }

    #[Test]
    public function testFetch(): void
    {
        $folder = Folder::factory()->createOne();

        /** @var Collection $subfolders */
        $subfolders = Folder::factory()->for($folder, 'parent')->count(2)->create();

        $response = $this->getAs('/api/browse/folders?folder=' . $folder->id)->assertJsonStructure([
            'current' => FolderResource::JSON_STRUCTURE,
            'ancestors' => [],
            'subfolders' => [0 => FolderResource::JSON_STRUCTURE],
        ]);

        static::assertSame($folder->id, $response->json('current.id'));
        static::assertEqualsCanonicalizing($subfolders->pluck('id')->toArray(), $response->json('subfolders.*.id'));
    }

    #[Test]
    public function tesFetchUnderMediaRoot(): void
    {
        $subfolders = Folder::factory()->createMany(2);

        $response = $this->getAs('/api/browse/folders')->assertJsonStructure([
            'current',
            'ancestors',
            'subfolders' => [0 => FolderResource::JSON_STRUCTURE],
        ]);

        static::assertNull($response->json('current'));
        static::assertEqualsCanonicalizing($subfolders->pluck('id')->toArray(), $response->json('subfolders.*.id'));
    }

    #[Test]
    public function fetchReturnsAncestorChain(): void
    {
        $grandparent = Folder::factory()->createOne(['path' => 'Music']);
        $parent = Folder::factory()->for($grandparent, 'parent')->createOne(['path' => 'Music/Rock']);
        $folder = Folder::factory()->for($parent, 'parent')->createOne(['path' => 'Music/Rock/PinkFloyd']);

        $response = $this->getAs('/api/browse/folders?folder=' . $folder->id)->assertOk();

        static::assertSame([$grandparent->id, $parent->id], $response->json('ancestors.*.id'));
    }
}
