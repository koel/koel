<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\TaggedItemsResource;
use App\Http\Resources\TagResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Song;
use App\Models\Tag;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class TagTest extends TestCase
{
    #[Test]
    public function listOnlyTheUsersOwnTags(): void
    {
        $user = create_user();
        Tag::factory()->for($user)->createMany(2);
        Tag::factory()->createOne();

        $this->getAs('api/tags', $user)->assertJsonStructure([0 => TagResource::JSON_STRUCTURE])->assertJsonCount(2);
    }

    #[Test]
    public function countTheItemsOfEachTag(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createMany(2));
        $tag->albums()->attach(Album::factory()->createOne());
        $tag->artists()->attach(Artist::factory()->createOne());

        $this->getAs('api/tags', $tag->user)->assertJsonPath('0.item_count', 4);
    }

    #[Test]
    public function rename(): void
    {
        $tag = Tag::factory()->createOne(['name' => 'Chill']);

        $this->putAs("api/tags/{$tag->id}", ['name' => 'Mellow'], $tag->user)->assertJsonPath('name', 'Mellow');

        self::assertSame('Mellow', $tag->refresh()->name);
    }

    #[Test]
    public function renameToANameTheUserAlreadyHasMergesTheTags(): void
    {
        $user = create_user();
        $mellow = Tag::factory()->for($user)->createOne(['name' => 'Mellow']);
        $tag = Tag::factory()->for($user)->createOne(['name' => 'Chill']);

        $this->putAs("api/tags/{$tag->id}", ['name' => 'Mellow'], $user)->assertJsonPath('id', $mellow->id);

        self::assertModelMissing($tag);
    }

    #[Test]
    public function refuseRenamingSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne(['name' => 'Chill']);

        $this->putAs("api/tags/{$tag->id}", ['name' => 'Mellow'], create_user())->assertForbidden();

        self::assertSame('Chill', $tag->refresh()->name);
    }

    #[Test]
    public function destroy(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createOne());

        $this->deleteAs("api/tags/{$tag->id}", [], $tag->user)->assertNoContent();

        self::assertModelMissing($tag);
    }

    #[Test]
    public function refuseDeletingSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne();

        $this->deleteAs("api/tags/{$tag->id}", [], create_user())->assertForbidden();

        self::assertModelExists($tag);
    }

    #[Test]
    public function fetchTaggedSongsAlbumsAndArtists(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createMany(2));
        $tag->albums()->attach(Album::factory()->createOne());
        $tag->artists()->attach(Artist::factory()->createOne());
        Song::factory()->createOne();

        $this
            ->getAs("api/tags/{$tag->id}/items", $tag->user)
            ->assertJsonStructure(TaggedItemsResource::JSON_STRUCTURE)
            ->assertJsonCount(2, 'songs')
            ->assertJsonCount(1, 'albums')
            ->assertJsonCount(1, 'artists');
    }

    #[Test]
    public function refuseFetchingItemsOfSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne();

        $this->getAs("api/tags/{$tag->id}/items", create_user())->assertForbidden();
    }

    #[Test]
    public function fetchTagsSharedBySeveralItems(): void
    {
        $user = create_user();
        $artists = Artist::factory()->createMany(2);
        [$shared, $partial] = Tag::factory()->for($user)->createMany(2);
        $shared->artists()->attach($artists);
        $partial->artists()->attach($artists->first());

        $this
            ->postAs('api/tags/shared', ['type' => 'artist', 'ids' => $artists->modelKeys()], $user)
            ->assertJsonCount(1)
            ->assertJsonPath('0.id', $shared->id);
    }

    #[Test]
    public function updateTheTagsOfSeveralItems(): void
    {
        $user = create_user();
        $songs = Song::factory()->createMany(2);
        $removed = Tag::factory()->for($user)->createOne(['name' => 'Rock']);
        $removed->songs()->attach($songs);

        $this
            ->putAs(
                'api/tags/assignments',
                [
                    'type' => 'playable',
                    'ids' => $songs->modelKeys(),
                    'add' => ['Chill'],
                    'remove' => ['Rock'],
                ],
                $user,
            )
            ->assertJsonStructure([0 => TagResource::JSON_STRUCTURE])
            ->assertJsonCount(1);

        self::assertModelMissing($removed);
        self::assertSame(
            2,
            Tag::query()
                ->whereBelongsTo($user)
                ->where('name', 'Chill')
                ->sole()
                ->songs()
                ->count(),
        );
    }
}
