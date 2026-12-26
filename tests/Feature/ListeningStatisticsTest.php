<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\ListeningStatisticsResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Play;
use App\Models\Song;
use Illuminate\Support\Carbon;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class ListeningStatisticsTest extends TestCase
{
    public function setUp(): void
    {
        parent::setUp();

        Carbon::setTestNow('2026-10-09 15:30:00');
    }

    #[Test]
    public function countOnlyPlaysInThePeriod(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne(['length' => 200]);

        Play::factory()
            ->for($user)
            ->for($song)
            ->state(['played_at' => now()->subDays(2)])
            ->createMany(2);
        Play::factory()
            ->for($user)
            ->for($song)
            ->createOne(['played_at' => now()->subDays(20)]);

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertOk()
            ->assertJsonStructure(ListeningStatisticsResource::JSON_STRUCTURE)
            ->assertJsonPath('summary.plays', 2)
            ->assertJsonPath('summary.listening_time', 400)
            ->assertJsonPath('summary.song_count', 1);

        $this->getAs('api/me/listening-statistics?period=month', $user)->assertJsonPath('summary.plays', 3);
    }

    #[Test]
    public function leaveOutOtherUsersPlays(): void
    {
        $user = create_user();
        Play::factory()->for($user)->createOne();
        Play::factory()->createMany(3);

        $this->getAs('api/me/listening-statistics?period=all', $user)->assertJsonPath('summary.plays', 1);
    }

    #[Test]
    public function rankTheMostPlayedSongsFirst(): void
    {
        $user = create_user();
        $favorite = Song::factory()->createOne();
        $other = Song::factory()->createOne();

        Play::factory()->for($user)->for($other)->createOne();
        Play::factory()->for($user)->for($favorite)->createMany(3);

        $this
            ->getAs('api/me/listening-statistics?period=all', $user)
            ->assertJsonPath('top_songs.0.song.id', $favorite->id)
            ->assertJsonPath('top_songs.0.plays', 3)
            ->assertJsonPath('top_songs.1.song.id', $other->id);
    }

    #[Test]
    public function countPlaysAndListeningTimePerUtcHour(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne(['length' => 100]);

        Play::factory()->for($user)->for($song)->createOne(['played_at' => '2026-10-09 14:05:00']);
        Play::factory()->for($user)->for($song)->createOne(['played_at' => '2026-10-09 14:55:00']);
        Play::factory()->for($user)->for($song)->createOne(['played_at' => '2026-10-09 15:10:00']);

        $this->getAs('api/me/listening-statistics?period=week', $user)->assertJsonPath('hourly_listening', [
            ['hour' => '2026-10-09T14:00:00Z', 'plays' => 2, 'listening_time' => 200],
            ['hour' => '2026-10-09T15:00:00Z', 'plays' => 1, 'listening_time' => 100],
        ]);
    }

    #[Test]
    public function rejectAnUnknownPeriod(): void
    {
        $this->getAs('api/me/listening-statistics?period=decade')->assertUnprocessable();
    }

    #[Test]
    public function compareWithThePreviousPeriod(): void
    {
        $user = create_user();

        $song = Song::factory()->createOne(['length' => 180]);

        Play::factory()->for($user)->createOne(['played_at' => now()->subDays(2)]);
        Play::factory()
            ->for($user)
            ->for($song)
            ->createOne(['played_at' => now()->subDays(10)]);
        Play::factory()->for($user)->createOne(['played_at' => now()->subDays(20)]);

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertJsonPath('previous_summary.plays', 1)
            ->assertJsonPath('previous_summary.listening_time', 180)
            ->assertJsonPath('previous_summary.song_count', 1);
    }

    #[Test]
    public function countSongsAndArtistsHeardForTheFirstTime(): void
    {
        $user = create_user();
        $familiar = Song::factory()->createOne();
        $newSong = Song::factory()->for(Artist::factory()->createOne())->createOne();

        Play::factory()
            ->for($user)
            ->for($familiar)
            ->createOne(['played_at' => now()->subDays(20)]);
        Play::factory()
            ->for($user)
            ->for($familiar)
            ->createOne(['played_at' => now()->subDays(2)]);
        Play::factory()
            ->for($user)
            ->for($newSong)
            ->createOne(['played_at' => now()->subDays(1)]);

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertJsonPath('discoveries.song_count', 1)
            ->assertJsonPath('discoveries.artist_count', 1);
    }

    #[Test]
    public function leaveOutComparisonsForAllTime(): void
    {
        $user = create_user();
        Play::factory()->for($user)->createOne();

        $this
            ->getAs('api/me/listening-statistics?period=all', $user)
            ->assertJsonPath('previous_summary', null)
            ->assertJsonPath('discoveries', null);
    }

    #[Test]
    public function countTheStreakInTheGivenTimezone(): void
    {
        $user = create_user();

        Play::factory()->for($user)->createOne(['played_at' => '2026-10-08 23:30:00']);
        Play::factory()->for($user)->createOne(['played_at' => '2026-10-09 10:00:00']);

        $this->getAs('api/me/listening-statistics?period=week&timezone=Asia/Tokyo', $user)->assertJsonPath(
            'streak.longest_days',
            1,
        );
    }

    #[Test]
    public function countTheStreakFromPlaysBeforeThePeriod(): void
    {
        $user = create_user();

        foreach ([20, 19, 18, 1] as $daysAgo) {
            Play::factory()->for($user)->createOne(['played_at' => now()->subDays($daysAgo)]);
        }

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertJsonPath('streak.longest_days', 3)
            ->assertJsonPath('streak.current_days', 1);
    }

    #[Test]
    public function countTheAllTimeStreak(): void
    {
        $user = create_user();

        foreach ([30, 29, 28, 27, 2, 1, 0] as $daysAgo) {
            Play::factory()->for($user)->createOne(['played_at' => now()->subDays($daysAgo)]);
        }

        $this
            ->getAs('api/me/listening-statistics?period=all', $user)
            ->assertJsonPath('streak.longest_days', 4)
            ->assertJsonPath('streak.current_days', 3);
    }

    #[Test]
    public function rankArtistsByListeningTime(): void
    {
        $user = create_user();
        $longSong = Song::factory()->for(Artist::factory()->createOne())->createOne(['length' => 600]);
        $shortSong = Song::factory()->for(Artist::factory()->createOne())->createOne(['length' => 60]);

        Play::factory()->for($user)->for($shortSong)->state(['played_at' => now()->subDay()])->createMany(3);
        Play::factory()->for($user)->for($longSong)->createOne(['played_at' => now()->subDay()]);

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertJsonPath('top_artists.0.artist.id', $longSong->artist_id)
            ->assertJsonPath('top_artists.0.listening_time', 600)
            ->assertJsonPath('top_artists.1.artist.id', $shortSong->artist_id);
    }

    #[Test]
    public function rankGenresByListeningTime(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne(['length' => 300]);
        $song->syncGenres('Power Metal');

        Play::factory()->for($user)->for($song)->state(['played_at' => now()->subDay()])->createMany(2);

        $this
            ->getAs('api/me/listening-statistics?period=week', $user)
            ->assertJsonPath('top_genres.0.name', 'Power Metal')
            ->assertJsonPath('top_genres.0.listening_time', 600);
    }

    #[Test]
    public function giveArtistsWithoutAPhotoTheirMostListenedAlbumCover(): void
    {
        $user = create_user();
        $artist = Artist::factory()->createOne(['image' => '']);
        $favoriteAlbum = Album::factory()->for($artist)->createOne(['cover' => 'favorite.webp']);
        $otherAlbum = Album::factory()->for($artist)->createOne(['cover' => 'other.webp']);

        Play::factory()
            ->for($user)
            ->for(Song::factory()->for($artist)->for($favoriteAlbum)->createOne(['length' => 300]))
            ->createOne(['played_at' => now()->subDay()]);
        Play::factory()
            ->for($user)
            ->for(Song::factory()->for($artist)->for($otherAlbum)->createOne(['length' => 100]))
            ->createOne(['played_at' => now()->subDay()]);

        $this->getAs('api/me/listening-statistics?period=week', $user)->assertJsonPath(
            'top_artists.0.album_cover',
            image_storage_url('favorite.webp'),
        );
    }
}
