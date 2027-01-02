<?php

declare(strict_types=1);

namespace Tests\Feature\Subsonic;

use App\Events\PlaybackStarted;
use App\Facades\Dispatcher;
use App\Jobs\ScrobbleJob;
use App\Models\Interaction;
use App\Models\Play;
use App\Models\Song;
use Illuminate\Support\Facades\Event;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class ScrobbleTest extends TestCase
{
    #[Test]
    public function recordsPlayCountForEachSong(): void
    {
        $user = create_user();
        $songs = Song::factory()->count(2)->create(['owner_id' => $user->id]);
        $ids = implode('&', array_map(static fn (Song $song): string => 'id=' . $song->id, $songs->all()));
        Dispatcher::expects('dispatch')->twice();

        $this
            ->getJson("/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json&{$ids}")
            ->assertOk()
            ->assertJsonPath('subsonic-response.status', 'ok');

        foreach ($songs as $song) {
            $interaction = Interaction::query()->where('user_id', $user->id)->where('song_id', $song->id)->first();

            self::assertNotNull($interaction);
            self::assertSame(1, $interaction->play_count);
        }
    }

    #[Test]
    public function scrobbleToConnectedServicesAtTheGivenTime(): void
    {
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne();

        Dispatcher::expects('dispatch')->andReturnUsing(static function (ScrobbleJob $job) use ($song): void {
            self::assertTrue($song->is($job->song));
            self::assertSame(1_700_000_000, $job->timestamp);
        });

        $this->getJson(
            "/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json&id={$song->id}&time=1700000000123",
        )->assertJsonPath('subsonic-response.status', 'ok');
    }

    #[Test]
    public function recordEachPlayAtItsGivenTime(): void
    {
        Dispatcher::spy();
        $user = create_user();
        [$earlierSong, $laterSong] = Song::factory()->for($user, 'owner')->createMany(2);

        $this->getJson(
            "/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json"
            . "&id={$laterSong->id}&id={$earlierSong->id}&time=1700003600000&time=1700000000123",
        )->assertJsonPath('subsonic-response.status', 'ok');

        $playTimes = [
            $laterSong->id => '2023-11-14 23:13:20',
            $earlierSong->id => '2023-11-14 22:13:20',
        ];

        foreach ($playTimes as $songId => $playedAt) {
            $this->assertDatabaseHas(Play::class, [
                'user_id' => $user->id,
                'song_id' => $songId,
                'played_at' => $playedAt,
            ]);

            $this->assertDatabaseHas(Interaction::class, [
                'user_id' => $user->id,
                'song_id' => $songId,
                'last_played_at' => $playedAt,
            ]);
        }
    }

    #[Test]
    public function recordPlaysSentWithKeyedIds(): void
    {
        Dispatcher::spy();
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne();

        $this->getJson(
            "/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json&id[first]={$song->id}&time[]=1700000000000",
        )->assertJsonPath('subsonic-response.status', 'ok');

        $this->assertDatabaseHas(Play::class, [
            'user_id' => $user->id,
            'song_id' => $song->id,
            'played_at' => '2023-11-14 22:13:20',
        ]);
    }

    #[Test]
    public function recordPlayAtTimeZero(): void
    {
        Dispatcher::spy();
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne();

        $this->getJson(
            "/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json&id={$song->id}&time=0",
        )->assertJsonPath('subsonic-response.status', 'ok');

        $this->assertDatabaseHas(Play::class, [
            'user_id' => $user->id,
            'song_id' => $song->id,
            'played_at' => '1970-01-01 00:00:00',
        ]);
    }

    #[Test]
    public function announceNowPlayingWithoutSubmission(): void
    {
        Event::fake([PlaybackStarted::class]);
        $user = create_user();
        $song = Song::factory()->for($user, 'owner')->createOne();

        $this->getJson("/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json&id={$song->id}&submission=false");

        Event::assertDispatched(PlaybackStarted::class, static fn (PlaybackStarted $event) => $song->is($event->song));
    }

    #[Test]
    public function submissionFalseSkipsPlayCount(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne(['owner_id' => $user->id]);

        $this->getJson(
            "/rest/scrobble.view?apiKey={$user->subsonic_api_key}" . "&f=json&id={$song->id}&submission=false",
        )->assertOk();

        self::assertNull(Interaction::query()->where('user_id', $user->id)->where('song_id', $song->id)->first());
    }

    #[Test]
    public function missingIdReturnsCode10(): void
    {
        $user = create_user();

        $this
            ->getJson("/rest/scrobble.view?apiKey={$user->subsonic_api_key}&f=json")
            ->assertOk()
            ->assertJsonPath('subsonic-response.error.code', 10);
    }
}
