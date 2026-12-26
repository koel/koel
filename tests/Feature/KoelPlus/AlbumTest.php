<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Http\Resources\AlbumResource;
use App\Models\Album;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_admin;
use function Tests\create_user;

class AlbumTest extends PlusTestCase
{
    #[Test]
    public function updateAsOwner(): void
    {
        $album = Album::factory()->createOne();

        $this->putAs(
            "api/albums/{$album->id}",
            [
                'name' => 'Updated Album Name',
                'year' => 2023,
            ],
            $album->user,
        )->assertJsonStructure(AlbumResource::JSON_STRUCTURE);

        $album->refresh();

        self::assertEquals('Updated Album Name', $album->name);
        self::assertEquals(2023, $album->year);
    }

    #[Test]
    public function adminCannotUpdateIfNonOwner(): void
    {
        $album = Album::factory()->createOne();
        $scaryBossMan = create_admin();

        self::assertFalse($album->belongsToUser($scaryBossMan));

        $this->putAs(
            "api/albums/{$album->id}",
            [
                'name' => 'Updated Album Name',
                'year' => 2023,
            ],
            $scaryBossMan,
        )->assertForbidden();
    }

    #[Test]
    public function updateForbiddenForNonOwners(): void
    {
        $album = Album::factory()->createOne();
        $randomDude = create_user();

        self::assertFalse($album->belongsToUser($randomDude));

        $this->putAs(
            "api/albums/{$album->id}",
            [
                'name' => 'Updated Album Name',
                'year' => 2023,
            ],
            $randomDude,
        )->assertForbidden();
    }

    #[Test]
    public function showIncludesEditPermissionForOwner(): void
    {
        $album = Album::factory()->createOne();

        $this->getAs("api/albums/{$album->id}", $album->user)->assertJsonPath('permissions.edit', true);
    }

    #[Test]
    public function updatingToNameOfAlbumOwnedBySomeoneElseFails(): void
    {
        $existingAlbum = Album::factory()->createOne(['name' => 'Black Album']);
        $album = Album::factory()->for($existingAlbum->artist)->createOne();

        $this->putAs(
            "api/albums/{$album->id}",
            ['name' => 'Black Album', 'merge' => true],
            $album->user,
        )->assertJsonValidationErrors(['name' => 'An album with the same name already exists for this artist.']);

        self::assertModelExists($album);
    }
}
