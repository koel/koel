<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Models\Song;
use App\Models\Tag;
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

    #[Test]
    public function queueTaggedSongsByTitleLeavingOutHiddenOnes(): void
    {
        $user = create_user();
        $song = static fn (string $title): Song => Song::factory()->for($user, 'owner')->createOne(['title' => $title]);
        [$second, $first, $hidden, $last] = [$song('Bravo'), $song('Alpha'), $song('Aardvark'), $song('Charlie')];
        $tag = Tag::factory()->for($user)->createOne();
        $tag->songs()->attach([$first->id, $second->id, $hidden->id, $last->id]);
        $user->hiddenSongs()->attach($hidden);
        $song('Aaron');

        $this->getAs("api/tags/{$tag->id}/songs/queue?limit=2&random=false", $user)->assertJsonPath('*.id', [
            $first->id,
            $second->id,
        ]);
    }
}
