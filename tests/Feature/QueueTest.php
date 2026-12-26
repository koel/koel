<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\SongResource;
use App\Models\PodcastUserPivot;
use App\Models\QueueState;
use App\Models\Song;
use App\Services\Podcast\PodcastService;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class QueueTest extends TestCase
{
    public const QUEUE_STATE_JSON_STRUCTURE = [
        'current_song',
        'songs' => ['*' => SongResource::JSON_STRUCTURE],
        'playback_position',
    ];

    #[Test]
    public function getEmptyState(): void
    {
        $this->getAs('api/queue/state')->assertJsonStructure(self::QUEUE_STATE_JSON_STRUCTURE);
    }

    #[Test]
    public function getExistingState(): void
    {
        $queueState = QueueState::factory()->createOne([
            'current_song_id' => Song::factory(),
            'playback_position' => 123,
        ]);

        $this->getAs('api/queue/state', $queueState->user)->assertJsonStructure(self::QUEUE_STATE_JSON_STRUCTURE);
    }

    #[Test]
    public function updateStateWithoutExistingState(): void
    {
        $user = create_user();

        $this->assertDatabaseMissing(QueueState::class, ['user_id' => $user->id]);

        $songIds = Song::factory()->createMany(2)->modelKeys();

        $this->putAs('api/queue/state', ['songs' => $songIds], $user)->assertNoContent();

        /** @var QueueState $queue */
        $queue = QueueState::query()->whereBelongsTo($user)->firstOrFail();
        self::assertEqualsCanonicalizing($songIds, $queue->song_ids);
    }

    #[Test]
    public function updateStateWithEmptySongList(): void
    {
        $user = create_user();

        $this->assertDatabaseMissing(QueueState::class, ['user_id' => $user->id]);

        $this->putAs('api/queue/state', ['songs' => []], $user)->assertNoContent();

        /** @var QueueState $queue */
        $queue = QueueState::query()->whereBelongsTo($user)->firstOrFail();
        self::assertSame([], $queue->song_ids);
    }

    #[Test]
    public function updatePlaybackStatus(): void
    {
        $state = QueueState::factory()->createOne();
        $song = Song::factory()->createOne();

        $this->putAs(
            'api/queue/playback-status',
            ['song' => $song->id, 'position' => 123],
            $state->user,
        )->assertNoContent();

        $state->refresh();
        self::assertSame($song->id, $state->current_song_id);
        self::assertSame(123, $state->playback_position);
        $anotherSong = Song::factory()->createOne();

        $this->putAs(
            'api/queue/playback-status',
            ['song' => $anotherSong->id, 'position' => 456],
            $state->user,
        )->assertNoContent();

        $state->refresh();
        self::assertSame($anotherSong->id, $state->current_song_id);
        self::assertSame(456, $state->playback_position);
    }

    #[Test]
    public function updatePlaybackStatusOfEpisodeUpdatesPodcastProgress(): void
    {
        $episode = Song::factory()->asEpisode()->createOne();
        $state = QueueState::factory()->createOne();
        $user = $state->user;
        app(PodcastService::class)->subscribeUserToPodcast($user, $episode->podcast);

        $this->putAs(
            'api/queue/playback-status',
            ['song' => $episode->id, 'position' => 123],
            $user,
        )->assertNoContent();

        /** @var PodcastUserPivot $subscription */
        $subscription = $episode->podcast->subscribers->sole('id', $user->id)->pivot;

        self::assertSame($episode->id, $subscription->state->currentEpisode);
        self::assertSame(123, $subscription->state->progresses[$episode->id]);
    }

    #[Test]
    public function fetchSongs(): void
    {
        Song::factory()->createMany(10);

        $this
            ->getAs('api/queue/fetch?order=rand&limit=5')
            ->assertJsonStructure([0 => SongResource::JSON_STRUCTURE])
            ->assertJsonCount(5, '*');

        $this
            ->getAs('api/queue/fetch?order=asc&sort=title&limit=5')
            ->assertJsonStructure([0 => SongResource::JSON_STRUCTURE])
            ->assertJsonCount(5, '*');
    }
}
