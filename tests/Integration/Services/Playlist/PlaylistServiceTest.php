<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Playlist;

use App\Enums\Placement;
use App\Models\Album;
use App\Models\PlaylistFolder;
use App\Models\Podcast;
use App\Models\Song;
use App\Repositories\PlaylistRepository;
use App\Services\LibrarySummaryService;
use App\Services\Playlist\PlaylistService;
use App\Services\Podcast\PodcastService;
use App\Values\Playlist\PlaylistCreateData;
use App\Values\Playlist\PlaylistUpdateData;
use App\Values\SmartPlaylist\SmartPlaylistRuleGroupCollection;
use InvalidArgumentException;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;
use Tests\TestCase;

use function Tests\create_playlist;
use function Tests\create_user;
use function Tests\minimal_base64_encoded_image;

class PlaylistServiceTest extends TestCase
{
    private PlaylistService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(PlaylistService::class);
    }

    #[Test]
    public function createPlaylist(): void
    {
        $user = create_user();

        $data = PlaylistCreateData::make(name: 'foo', description: 'bar', cover: minimal_base64_encoded_image());

        $playlist = $this->service->createPlaylist($data, $user);

        self::assertSame('foo', $playlist->name);
        self::assertSame('bar', $playlist->description);
        self::assertTrue($user->is($playlist->owner));
        self::assertFalse($playlist->is_smart);
        self::assertNotNull($playlist->cover);
    }

    #[Test]
    public function createPlaylistWithSongs(): void
    {
        $songs = Song::factory()->createMany(2);
        $user = create_user();

        $data = PlaylistCreateData::make(
            name: 'foo',
            description: 'bar',
            cover: minimal_base64_encoded_image(),
            playableIds: $songs->modelKeys(),
        );

        $playlist = $this->service->createPlaylist($data, $user);

        self::assertSame('foo', $playlist->name);
        self::assertSame('bar', $playlist->description);
        self::assertTrue($user->is($playlist->owner));
        self::assertFalse($playlist->is_smart);
        self::assertEqualsCanonicalizing($playlist->playables->modelKeys(), $songs->modelKeys());
    }

    #[Test]
    public function createPlaylistWithoutCover(): void
    {
        $user = create_user();

        $data = PlaylistCreateData::make(name: 'foo', description: 'bar');

        $playlist = $this->service->createPlaylist($data, $user);

        self::assertSame('foo', $playlist->name);
        self::assertSame('bar', $playlist->description);
        self::assertTrue($user->is($playlist->owner));
        self::assertFalse($playlist->is_smart);
        self::assertNull($playlist->cover);
    }

    #[Test]
    public function createSmartPlaylist(): void
    {
        $rules = SmartPlaylistRuleGroupCollection::create([
            [
                'id' => '45368b8f-fec8-4b72-b826-6b295af0da65',
                'rules' => [
                    [
                        'id' => '8cfa8700-fbc0-4078-b175-af31c20a3582',
                        'model' => 'title',
                        'operator' => 'is',
                        'value' => ['foo'],
                    ],
                ],
            ],
        ]);

        $user = create_user();

        $data = PlaylistCreateData::make(name: 'foo', description: 'bar', ruleGroups: $rules);

        $playlist = $this->service->createPlaylist($data, $user);

        self::assertSame('foo', $playlist->name);
        self::assertSame('bar', $playlist->description);
        self::assertTrue($user->is($playlist->owner));
        self::assertTrue($playlist->is_smart);
    }

    #[Test]
    public function createPlaylistInFolder(): void
    {
        $folder = PlaylistFolder::factory()->createOne();

        $data = PlaylistCreateData::make(name: 'foo', description: 'bar', folderId: $folder->id);

        $playlist = $this->service->createPlaylist($data, $folder->user);

        self::assertSame('foo', $playlist->name);
        self::assertSame('bar', $playlist->description);
        self::assertTrue($folder->ownedBy($playlist->owner));
    }

    #[Test]
    public function updateSimplePlaylist(): void
    {
        $playlist = create_playlist(['name' => 'foo']);

        $this->service->updatePlaylist($playlist, PlaylistUpdateData::make(name: 'bar', description: 'baz'));

        self::assertSame('bar', $playlist->name);
        self::assertSame('baz', $playlist->description);
    }

    #[Test]
    public function updateSmartPlaylist(): void
    {
        $rules = SmartPlaylistRuleGroupCollection::create([
            [
                'id' => '45368b8f-fec8-4b72-b826-6b295af0da65',
                'rules' => [
                    [
                        'id' => '8cfa8700-fbc0-4078-b175-af31c20a3582',
                        'model' => 'title',
                        'operator' => 'is',
                        'value' => ['foo'],
                    ],
                ],
            ],
        ]);

        $playlist = create_playlist(['name' => 'foo', 'rules' => $rules]);

        $data = PlaylistUpdateData::make(
            name: 'bar',
            description: 'baz',
            ruleGroups: SmartPlaylistRuleGroupCollection::create([
                [
                    'id' => '45368b8f-fec8-4b72-b826-6b295af0da65',
                    'rules' => [
                        [
                            'id' => '8cfa8700-fbc0-4078-b175-af31c20a3582',
                            'model' => 'title',
                            'operator' => 'is',
                            'value' => ['bar'],
                        ],
                    ],
                ],
            ]),
        );

        $this->service->updatePlaylist($playlist, $data);

        $playlist->refresh();

        self::assertSame('bar', $playlist->name);
        self::assertSame('baz', $playlist->description);
        self::assertTrue($playlist->is_smart);
        self::assertSame(['bar'], $playlist->rule_groups->first()->rules->first()->value);
    }

    #[Test]
    public function addSongsToPlaylist(): void
    {
        $playlist = create_playlist();
        $playlist->addPlayables(Song::factory()->createMany(2));
        $songs = Song::factory()->createMany(2);

        $addedSongs = $this->service->addPlayablesToPlaylist($playlist, $songs, $playlist->owner);
        $playlist->refresh();

        self::assertCount(2, $addedSongs);
        self::assertCount(4, $playlist->playables);
        self::assertEqualsCanonicalizing($addedSongs->modelKeys(), $songs->modelKeys());
        $songs->each(static fn (Song $song) => self::assertTrue($playlist->playables->contains($song)));
    }

    #[Test]
    public function addMoreSongsThanOneBatchToPlaylist(): void
    {
        $playlist = create_playlist();
        $existingSongs = Song::factory()->createMany(2);
        $playlist->addPlayables($existingSongs);
        $songs = Song::factory()->for(Album::factory()->createOne())->createMany(1001);

        $this->service->addPlayablesToPlaylist($playlist, $songs, $playlist->owner);

        $positions = app(PlaylistRepository::class)->getPlayablePositionsInPlaylist(
            $playlist,
            $existingSongs->merge($songs)->modelKeys(),
        );

        self::assertSame(range(1, 1003), $positions->sort()->values()->all());
        self::assertSame($existingSongs->merge($songs)->modelKeys(), $positions->sort()->keys()->all());
    }

    #[Test]
    public function addSongsAlreadyInPlaylistSkipsThem(): void
    {
        $playlist = create_playlist();
        $songs = Song::factory()->createMany(3);
        $playlist->addPlayables($songs->take(2));

        $addedSongs = $this->service->addPlayablesToPlaylist($playlist, $songs->skip(1), $playlist->owner);
        $playlist->refresh();

        self::assertCount(2, $addedSongs);
        self::assertSame($songs->modelKeys(), $playlist->playables->modelKeys());
        self::assertSame([1, 2, 3], $playlist->playables->pluck('pivot.position')->all());
    }

    #[Test]
    public function addEpisodesToPlaylist(): void
    {
        /** @var PodcastService $podcastService */
        $podcastService = app(PodcastService::class);

        $playlist = create_playlist();
        $playlist->addPlayables(Song::factory()->createMany(2));
        $podcast = Podcast::factory()->createOne();
        $episodes = Song::factory()->asEpisode()->for($podcast)->createMany(2);

        $podcastService->subscribeUserToPodcast($playlist->owner, $podcast);

        $addedEpisodes = $this->service->addPlayablesToPlaylist($playlist, $episodes, $playlist->owner);
        $playlist->refresh();

        self::assertCount(2, $addedEpisodes);
        self::assertCount(4, $playlist->playables);
        self::assertEqualsCanonicalizing($addedEpisodes->modelKeys(), $episodes->modelKeys());
    }

    #[Test]
    public function addMixOfSongsAndEpisodesToPlaylist(): void
    {
        $playlist = create_playlist();
        $playlist->addPlayables(Song::factory()->createMany(2));
        $playables = Song::factory()->asEpisode()->createMany(2)->merge(Song::factory()->createMany(2));

        $addedEpisodes = $this->service->addPlayablesToPlaylist($playlist, $playables, $playlist->owner);
        $playlist->refresh();

        self::assertCount(4, $addedEpisodes);
        self::assertCount(6, $playlist->playables);
        self::assertEqualsCanonicalizing($addedEpisodes->modelKeys(), $playables->modelKeys());
    }

    #[Test]
    public function privateSongsAreMadePublicWhenAddedToCollaborativePlaylist(): void
    {
        PlusTestCase::enablePlusLicense();

        $playlist = create_playlist();
        $user = create_user();
        $playlist->collaborators()->attach($user);
        $playlist->refresh();
        self::assertTrue($this->service->isPlaylistCollaborative($playlist));

        $songs = Song::factory()->for($user, 'owner')->private()->createMany(2);

        $this->service->addPlayablesToPlaylist($playlist, $songs, $user);

        $songs->each(static fn (Song $song) => self::assertTrue($song->refresh()->is_public));
    }

    #[Test]
    public function addingToCollaborativePlaylistKeepsOtherUsersPrivateSongsPrivate(): void
    {
        PlusTestCase::enablePlusLicense();

        $playlist = create_playlist();
        $collaborator = create_user();
        $playlist->collaborators()->attach($collaborator);
        $playlist->refresh();

        $othersPrivateSong = Song::factory()->private()->createOne();
        $playlist->addPlayables($othersPrivateSong);

        $this->service->addPlayablesToPlaylist(
            $playlist,
            Song::factory()->for($collaborator, 'owner')->createOne(),
            $collaborator,
        );

        self::assertFalse($othersPrivateSong->refresh()->is_public);
    }

    #[Test]
    public function makePlaylistSongsPublic(): void
    {
        $playlist = create_playlist();
        $ownSongs = Song::factory()->for($playlist->owner, 'owner')->private()->createMany(2);
        $othersPrivateSong = Song::factory()->private()->createOne();
        $playlist->addPlayables($ownSongs->merge([$othersPrivateSong]));

        $this->service->makePlaylistContentPublic($playlist, $playlist->owner);

        $ownSongs->each(static fn (Song $song) => self::assertTrue($song->refresh()->is_public));
        self::assertFalse($othersPrivateSong->refresh()->is_public);
    }

    #[Test]
    public function makePlaylistSongsPublicInvalidatesLibrarySummaries(): void
    {
        $playlist = create_playlist();
        $this->mock(LibrarySummaryService::class)->expects('markLibraryChanged');

        app(PlaylistService::class)->makePlaylistContentPublic($playlist, $playlist->owner);
    }

    #[Test]
    public function moveSongsInPlaylist(): void
    {
        $playlist = create_playlist();
        $songs = Song::factory()->createMany(4);
        $ids = $songs->modelKeys();
        $playlist->addPlayables($songs);

        $this->service->movePlayablesInPlaylist($playlist, [$ids[2], $ids[3]], $ids[0], Placement::AFTER);
        self::assertSame([$ids[0], $ids[2], $ids[3], $ids[1]], $playlist->refresh()->playables->modelKeys());

        $this->service->movePlayablesInPlaylist($playlist, [$ids[0]], $ids[3], Placement::BEFORE);
        self::assertSame([$ids[2], $ids[0], $ids[3], $ids[1]], $playlist->refresh()->playables->modelKeys());

        // move to the first position
        $this->service->movePlayablesInPlaylist($playlist, [$ids[0], $ids[1]], $ids[2], Placement::BEFORE);
        self::assertSame([$ids[0], $ids[1], $ids[2], $ids[3]], $playlist->refresh()->playables->modelKeys());

        // move to the last position
        $this->service->movePlayablesInPlaylist($playlist, [$ids[0], $ids[1]], $ids[3], Placement::AFTER);
        self::assertSame([$ids[2], $ids[3], $ids[0], $ids[1]], $playlist->refresh()->playables->modelKeys());
    }

    #[Test]
    public function patchDetailsUpdatesOnlyProvidedFields(): void
    {
        $playlist = create_playlist(['name' => 'Original', 'description' => 'Keep me']);

        $this->service->patchDetails($playlist, ['name' => 'Renamed']);

        $playlist->refresh();
        self::assertSame('Renamed', $playlist->name);
        self::assertSame('Keep me', $playlist->description);
    }

    #[Test]
    public function patchDetailsRejectsUnexpectedKeys(): void
    {
        $playlist = create_playlist();

        $this->expectException(InvalidArgumentException::class);

        $this->service->patchDetails($playlist, ['owner_id' => 'hijacked']);
    }
}
