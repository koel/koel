<?php

declare(strict_types=1);

namespace Tests\Integration\Services;

use App\Models\Interaction;
use App\Models\Play;
use App\Models\Song;
use App\Services\InteractionService;
use Illuminate\Support\Carbon;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class InteractionServiceTest extends TestCase
{
    private InteractionService $interactionService;

    public function setUp(): void
    {
        parent::setUp();

        $this->interactionService = app(InteractionService::class);
    }

    #[Test]
    public function increasePlayCount(): void
    {
        $interaction = Interaction::factory()->createOne();
        $currentCount = $interaction->play_count;
        $this->interactionService->increasePlayCount($interaction->song, $interaction->user);

        self::assertSame($currentCount + 1, $interaction->refresh()->play_count);
    }

    #[Test]
    public function logEachSongPlay(): void
    {
        $song = Song::factory()->createOne();
        $user = create_user();

        $this->interactionService->increasePlayCount($song, $user);
        $this->interactionService->increasePlayCount($song, $user);

        self::assertSame(2, Play::query()->whereBelongsTo($user)->whereBelongsTo($song)->count());
    }

    #[Test]
    public function keepTheLatestPlayAsLastPlayed(): void
    {
        $interaction = Interaction::factory()->createOne(['last_played_at' => '2026-10-05 18:00:00']);

        $this->interactionService->increasePlayCount(
            $interaction->song,
            $interaction->user,
            Carbon::parse('2026-10-04 18:00:00'),
        );

        self::assertSame('2026-10-05 18:00:00', $interaction->refresh()->last_played_at);
    }

    #[Test]
    public function doNotLogEpisodePlays(): void
    {
        $episode = Song::factory()->asEpisode()->createOne();

        $this->interactionService->increasePlayCount($episode, create_user());

        self::assertSame(0, Play::query()->count());
    }
}
