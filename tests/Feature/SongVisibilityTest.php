<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Models\Song;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_admin;

class SongVisibilityTest extends TestCase
{
    #[Test]
    public function changingVisibilityIsForbiddenInCommunityEdition(): void
    {
        $owner = create_admin();
        Song::factory()->createMany(2);

        $this->putAs('api/songs/publicize', ['songs' => Song::query()->get()->modelKeys()], $owner)->assertNotFound();

        $this->putAs('api/songs/privatize', ['songs' => Song::query()->get()->modelKeys()], $owner)->assertNotFound();
    }
}
