<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Models\Song;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_user;

class TagTest extends PlusTestCase
{
    #[Test]
    public function refuseTaggingSongsTheUserCannotAccess(): void
    {
        $user = create_user();
        $privateSong = Song::factory()->private()->createOne();

        $this->putAs(
            'api/tags/assignments',
            [
                'type' => 'playable',
                'ids' => [$privateSong->id],
                'add' => ['Chill'],
            ],
            $user,
        )->assertForbidden();

        self::assertFalse($user->tags()->exists());
    }
}
