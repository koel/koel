<?php

declare(strict_types=1);

namespace Tests\Unit\Services;

use App\Enums\TaggableType;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Podcast;
use App\Models\RadioStation;
use App\Models\Song;
use App\Models\Tag;
use App\Services\TagService;
use Illuminate\Support\Str;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_playlist;
use function Tests\create_user;

class TagServiceTest extends TestCase
{
    private TagService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(TagService::class);
    }

    #[Test]
    public function addTagsToEveryTaggableCreatingTheMissingOnes(): void
    {
        $user = create_user();
        $songs = Song::factory()->createMany(2);
        $chill = Tag::factory()->for($user)->createOne(['name' => 'Chill']);

        $this->service->updateTaggableTags(
            $user,
            TaggableType::PLAYABLE,
            $songs->modelKeys(),
            ['chill', ' Road Trip ', 'road trip'],
            [],
        );

        self::assertSame(['Chill', 'Road Trip'], $user->tags()->orderBy('name')->pluck('name')->all());
        self::assertEqualsCanonicalizing($songs->modelKeys(), $chill->songs()->pluck('songs.id')->all());
        self::assertEqualsCanonicalizing(
            $songs->modelKeys(),
            Tag::query()
                ->whereBelongsTo($user)
                ->where('name', 'Road Trip')
                ->sole()
                ->songs()
                ->pluck('songs.id')
                ->all(),
        );
    }

    #[Test]
    public function removeTagsFromEveryTaggableIgnoringCase(): void
    {
        $user = create_user();
        $albums = Album::factory()->createMany(2);
        $otherAlbum = Album::factory()->createOne();
        $tag = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        $tag->albums()->attach([...$albums->modelKeys(), $otherAlbum->id]);

        $this->service->updateTaggableTags($user, TaggableType::ALBUM, $albums->modelKeys(), [], ['CHILL']);

        self::assertSame([$otherAlbum->id], $tag->albums()->pluck('albums.id')->all());
    }

    #[Test]
    public function leaveOtherUsersTagsAlone(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne();
        $someoneElsesTag = Tag::factory()->createOne(['name' => 'Chill']);
        $someoneElsesTag->songs()->attach($song);

        $this->service->updateTaggableTags($user, TaggableType::PLAYABLE, [$song->id], [], ['Chill']);

        self::assertTrue($someoneElsesTag->songs()->whereKey($song->id)->exists());
    }

    #[Test]
    public function renameTag(): void
    {
        $tag = Tag::factory()->createOne(['name' => 'Chill']);

        self::assertSame('Mellow', $this->service->renameTag($tag, 'Mellow')->refresh()->name);
    }

    #[Test]
    public function deleteTheTagsThatRemovalLeavesEmpty(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne();
        $tag = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        $tag->songs()->attach($song);

        $this->service->updateTaggableTags($user, TaggableType::PLAYABLE, [$song->id], [], ['Chill']);

        self::assertModelMissing($tag);
    }

    #[Test]
    public function renameTagToAnotherOfTheUsersTagsMergesThem(): void
    {
        $user = create_user();
        [$sharedSong, $song] = Song::factory()->createMany(2);
        $album = Album::factory()->createOne();
        $artist = Artist::factory()->createOne();
        $podcast = Podcast::factory()->createOne();
        $station = RadioStation::factory()->createOne();
        $mellow = Tag::factory()->for($user)->createOne(['name' => 'Mellow']);
        $mellow->songs()->attach($sharedSong);
        $chill = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        $chill->songs()->attach([$sharedSong->id, $song->id]);
        $chill->albums()->attach($album);
        $chill->artists()->attach($artist);
        $chill->podcasts()->attach($podcast);
        $chill->radioStations()->attach($station);

        self::assertTrue($this->service->renameTag($chill, 'mellow')->is($mellow));

        self::assertModelMissing($chill);
        self::assertSame('Mellow', $mellow->refresh()->name);
        self::assertEqualsCanonicalizing([$sharedSong->id, $song->id], $mellow->songs()->pluck('songs.id')->all());
        self::assertSame([$album->id], $mellow->albums()->pluck('albums.id')->all());
        self::assertSame([$artist->id], $mellow->artists()->pluck('artists.id')->all());
        self::assertSame([$podcast->id], $mellow->podcasts()->pluck('podcasts.id')->all());
        self::assertSame([$station->id], $mellow->radioStations()->pluck('radio_stations.id')->all());
    }

    #[Test]
    public function mergingTagsPointsSmartPlaylistRulesToTheRemainingTag(): void
    {
        $user = create_user();
        $mellow = Tag::factory()->for($user)->createOne(['name' => 'Mellow']);
        $chill = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        $playlist = create_playlist([
            'rules' => [
                [
                    'id' => Str::uuid()->toString(),
                    'rules' => [
                        ['model' => 'tag', 'operator' => 'is', 'value' => [$chill->id]],
                        ['model' => 'tag', 'operator' => 'isNot', 'value' => [$mellow->id]],
                    ],
                ],
            ],
        ]);
        $playlist->users()->detach();
        $playlist->users()->attach($user, ['role' => 'owner']);

        $this->service->renameTag($chill, 'Mellow');

        self::assertSame(
            [[$mellow->id], [$mellow->id]],
            $playlist
                ->refresh()
                ->rules->first()
                ->rules->map(static fn ($rule): array => $rule->value)->all(),
        );
    }

    #[Test]
    public function addATagNamedZero(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne();

        $this->service->updateTaggableTags($user, TaggableType::PLAYABLE, [$song->id], ['0'], []);

        $tag = $user->tags()->sole();

        self::assertSame('0', $tag->name);
        self::assertTrue($tag->songs->contains($song));
    }

    #[Test]
    public function renameOnlyTheCaseOfATag(): void
    {
        $tag = Tag::factory()->createOne(['name' => 'Chill']);

        $renamed = $this->service->renameTag($tag, 'chill');

        self::assertTrue($renamed->is($tag));
        self::assertSame('chill', $tag->refresh()->name);
    }

    #[Test]
    public function transferTags(): void
    {
        [$source, $target] = Album::factory()->createMany(2);
        [$sourceTag, $sharedTag] = Tag::factory()->createMany(2);
        $source->tags()->attach([$sourceTag->id, $sharedTag->id]);
        $target->tags()->attach($sharedTag);

        $this->service->transferTags($source, $target);

        self::assertEqualsCanonicalizing([$sourceTag->id, $sharedTag->id], $target->tags()->pluck('tags.id')->all());
    }
}
