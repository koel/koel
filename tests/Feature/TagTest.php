<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\AlbumResource;
use App\Http\Resources\ArtistResource;
use App\Http\Resources\PodcastResource;
use App\Http\Resources\RadioStationResource;
use App\Http\Resources\SongResource;
use App\Http\Resources\TagResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Podcast;
use App\Models\RadioStation;
use App\Models\Song;
use App\Models\Tag;
use Illuminate\Support\Str;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_playlist;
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
        $tag->podcasts()->attach(Podcast::factory()->createOne());
        $tag->radioStations()->attach(RadioStation::factory()->createOne());

        $this->getAs('api/tags', $tag->user)->assertJsonPath('0.item_count', 6);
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
    public function mergingTagsPointsSmartPlaylistRulesToTheRemainingTag(): void
    {
        $user = create_user();
        $mellow = Tag::factory()->for($user)->createOne(['name' => 'Mellow']);
        $tag = Tag::factory()->for($user)->createOne(['name' => 'Chill']);
        $playlist = create_playlist([
            'rules' => [
                [
                    'id' => Str::uuid()->toString(),
                    'rules' => [
                        ['model' => 'tag', 'operator' => 'is', 'value' => [$tag->id]],
                        ['model' => 'tag', 'operator' => 'isNot', 'value' => [$tag->id]],
                    ],
                ],
            ],
        ]);
        $playlist->users()->detach();
        $playlist->users()->attach($user, ['role' => 'owner']);

        $this->putAs("api/tags/{$tag->id}", ['name' => 'Mellow'], $user)->assertSuccessful();

        self::assertSame(
            [[$mellow->id], [$mellow->id]],
            $playlist
                ->refresh()
                ->rules->first()
                ->rules->map(static fn ($rule): array => $rule->value)->all(),
        );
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
    public function paginateTaggedAlbumsAndArtists(): void
    {
        $tag = Tag::factory()->createOne();
        $album = Album::factory()->createOne();
        $artist = Artist::factory()->createOne();
        $tag->albums()->attach($album);
        $tag->artists()->attach($artist);
        Album::factory()->createOne();
        Artist::factory()->createOne();

        $this
            ->getAs("api/tags/{$tag->id}/albums?cursor=", $tag->user)
            ->assertJsonStructure(AlbumResource::CURSOR_PAGINATION_JSON_STRUCTURE)
            ->assertJsonPath('data.*.id', [$album->id]);

        $this
            ->getAs("api/tags/{$tag->id}/artists?cursor=", $tag->user)
            ->assertJsonStructure(ArtistResource::CURSOR_PAGINATION_JSON_STRUCTURE)
            ->assertJsonPath('data.*.id', [$artist->id]);
    }

    #[Test]
    public function paginateTaggedPodcastsAndRadioStations(): void
    {
        $tag = Tag::factory()->createOne();
        $podcast = Podcast::factory()->hasAttached($tag->user, relationship: 'subscribers')->createOne();
        $station = RadioStation::factory()->for($tag->user)->createOne();
        $tag->podcasts()->attach($podcast);
        $tag->radioStations()->attach($station);
        Podcast::factory()->hasAttached($tag->user, relationship: 'subscribers')->createOne();
        RadioStation::factory()->for($tag->user)->createOne();

        $this
            ->getAs("api/tags/{$tag->id}/podcasts?cursor=", $tag->user)
            ->assertJsonStructure(['data' => ['*' => PodcastResource::JSON_STRUCTURE], 'meta' => ['next_cursor']])
            ->assertJsonPath('data.*.id', [$podcast->id]);

        $this
            ->getAs("api/tags/{$tag->id}/radio-stations?cursor=", $tag->user)
            ->assertJsonStructure(['data' => ['*' => RadioStationResource::JSON_STRUCTURE], 'meta' => ['next_cursor']])
            ->assertJsonPath('data.*.id', [$station->id]);
    }

    #[Test]
    public function paginateTaggedSongs(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createMany(51));
        Song::factory()->createOne();

        $response = $this
            ->getAs("api/tags/{$tag->id}/songs?cursor=", $tag->user)
            ->assertJsonStructure(SongResource::CURSOR_PAGINATION_JSON_STRUCTURE)
            ->assertJsonCount(50, 'data');

        $this
            ->getAs("api/tags/{$tag->id}/songs?cursor=" . $response->json('meta.next_cursor'), $tag->user)
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('meta.next_cursor', null);
    }

    #[Test]
    public function showTheCountAndLengthOfTaggedSongs(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->count(2)->create(['length' => 30]));
        Song::factory()->createOne(['length' => 60]);

        $this->getAs("api/tags/{$tag->id}", $tag->user)->assertJsonPath('song_count', 2)->assertJsonPath('length', 60);
    }

    #[Test]
    public function queueTaggedSongs(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createMany(3));
        Song::factory()->createOne();

        $this->getAs("api/tags/{$tag->id}/songs/queue?limit=2&random=false", $tag->user)->assertJsonCount(2);
        $this->getAs("api/tags/{$tag->id}/songs/queue?limit=500&random=true", $tag->user)->assertJsonCount(3);
    }

    #[Test]
    public function refuseShowingOrQueueingSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne();

        $this->getAs("api/tags/{$tag->id}", create_user())->assertForbidden();
        $this->getAs("api/tags/{$tag->id}/songs/queue?limit=500", create_user())->assertForbidden();
    }

    #[Test]
    public function sortTaggedSongs(): void
    {
        $tag = Tag::factory()->createOne();
        $tag->songs()->attach(Song::factory()->createOne(['title' => 'Alpha']));
        $tag->songs()->attach(Song::factory()->createOne(['title' => 'Bravo']));

        $this->getAs(
            "api/tags/{$tag->id}/songs?cursor=&sort=title&order=desc",
            $tag->user,
        )->assertJsonPath('data.*.title', ['Bravo', 'Alpha']);
    }

    #[Test]
    public function refuseFetchingSongsOfSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne();

        $this->getAs("api/tags/{$tag->id}/songs", create_user())->assertForbidden();
    }

    #[Test]
    public function refuseFetchingTheOtherItemsOfSomeoneElsesTag(): void
    {
        $tag = Tag::factory()->createOne();

        $this->getAs("api/tags/{$tag->id}/albums", create_user())->assertForbidden();
        $this->getAs("api/tags/{$tag->id}/artists", create_user())->assertForbidden();
        $this->getAs("api/tags/{$tag->id}/podcasts", create_user())->assertForbidden();
        $this->getAs("api/tags/{$tag->id}/radio-stations", create_user())->assertForbidden();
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

    #[Test]
    public function tagPodcastsAndRadioStations(): void
    {
        $user = create_user();
        $podcast = Podcast::factory()->hasAttached($user, relationship: 'subscribers')->createOne();
        $station = RadioStation::factory()->for($user)->createOne();

        $this->putAs('api/tags/assignments', ['type' => 'podcast', 'ids' => [$podcast->id], 'add' => ['Chill']], $user);
        $this->putAs(
            'api/tags/assignments',
            ['type' => 'radio-station', 'ids' => [$station->id], 'add' => ['Chill']],
            $user,
        )->assertJsonPath('0.item_count', 2);

        self::assertTrue($podcast->tags()->where('name', 'Chill')->exists());
        self::assertTrue($station->tags()->where('name', 'Chill')->exists());
    }

    #[Test]
    public function refuseTaggingPodcastsAndRadioStationsTheUserCannotAccess(): void
    {
        $user = create_user();
        $podcast = Podcast::factory()->createOne();
        $station = RadioStation::factory()->createOne();

        $this->putAs(
            'api/tags/assignments',
            ['type' => 'podcast', 'ids' => [$podcast->id], 'add' => ['Chill']],
            $user,
        )->assertForbidden();

        $this->putAs(
            'api/tags/assignments',
            ['type' => 'radio-station', 'ids' => [$station->id], 'add' => ['Chill']],
            $user,
        )->assertForbidden();

        self::assertFalse($user->tags()->exists());
    }
}
