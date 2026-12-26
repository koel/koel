<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Facades\Dispatcher;
use App\Http\Resources\SongResource;
use App\Jobs\DeleteSongFilesJob;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Favorite;
use App\Models\Genre;
use App\Models\Rating;
use App\Models\Song;
use App\Models\SongAnalysis;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\Bus;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_admin;
use function Tests\create_user;

class SongTest extends TestCase
{
    #[Test]
    public function index(): void
    {
        Song::factory()->createMany(2);

        $this->getAs('api/songs')->assertJsonStructure(SongResource::PAGINATION_JSON_STRUCTURE);
        $this->getAs('api/songs?sort=title&order=desc')->assertJsonStructure(SongResource::PAGINATION_JSON_STRUCTURE);
    }

    #[Test]
    public function includeTheFileSize(): void
    {
        $song = Song::factory()->createOne(['file_size' => 12_345_678]);

        $this->getAs("api/songs/{$song->id}", $song->owner)->assertJsonPath('file_size', 12_345_678);
    }

    #[Test]
    public function indexWithCursorReturnsCursorPagination(): void
    {
        Song::factory()->createMany(51);

        $response = $this->getAs(
            'api/songs?cursor=',
        )->assertJsonStructure(SongResource::CURSOR_PAGINATION_JSON_STRUCTURE);

        self::assertCount(50, $response->json('data'));
        self::assertNotNull($response->json('meta.next_cursor'));
        self::assertNull($response->json('meta.prev_cursor'));

        $secondPage = $this->getAs(
            'api/songs?cursor=' . $response->json('meta.next_cursor'),
        )->assertJsonStructure(SongResource::CURSOR_PAGINATION_JSON_STRUCTURE);

        self::assertCount(1, $secondPage->json('data'));
        self::assertNull($secondPage->json('meta.next_cursor'));
        self::assertNotNull($secondPage->json('meta.prev_cursor'));
    }

    #[Test]
    public function sortingByGenreListsASongWithMultipleGenresOnce(): void
    {
        $song = Song::factory()->createOne();
        $song->genres()->attach(Genre::factory()->createMany(2));

        $this
            ->getAs('api/songs?sort=genre&order=asc', $song->owner)
            ->assertOk()
            ->assertJsonCount(1, 'data')
            ->assertJsonPath('data.0.id', $song->id);
    }

    /** @return array<string, array{string}> */
    public static function provideTitleSortKeys(): array
    {
        return [
            'short key' => ['title'],
            'column name' => ['songs.title'],
        ];
    }

    #[Test]
    #[DataProvider('provideTitleSortKeys')]
    public function sortingByTitleIgnoresTheLeadingArticle(string $sortKey): void
    {
        $user = create_user();
        $zebra = Song::factory()->for($user, 'owner')->createOne(['title' => 'The Zebra']);
        $xylophone = Song::factory()->for($user, 'owner')->createOne(['title' => 'Xylophone']);

        $ids = $this->getAs("api/songs?sort=$sortKey&order=asc", $user)->json('data.*.id');

        self::assertSame([$xylophone->id, $zebra->id], $ids);
    }

    #[Test]
    public function indexWithCursorTraversesAllSupportedSortsWithoutDuplicates(): void
    {
        $user = create_user();
        $songs = Song::factory()->createMany(60);

        foreach ($songs->take(20) as $i => $song) {
            Rating::factory()
                ->for($user)
                ->for($song, 'rateable')
                ->createOne(['rating' => ($i % 5) + 1]);
        }
        foreach ($songs->slice(20, 10) as $song) {
            Favorite::factory()->for($user)->for($song, 'favoriteable')->createOne();
        }

        $genres = Genre::factory()->createMany(2);

        foreach ($songs->slice(30, 20) as $song) {
            $song->genres()->attach($genres);
        }

        foreach ([
            'title',
            'track',
            'length',
            'year',
            'created_at',
            'artist_name',
            'album_name',
            'rating',
            'favorite',
            'genre',
        ] as $sort) {
            $allIds = [];
            $cursor = '';
            $pages = 0;

            while ($cursor !== null && $pages < 4) {
                $pages++;
                $r = $this
                    ->getAs("api/songs?cursor={$cursor}&sort={$sort}&order=desc", $user)
                    ->assertOk()
                    ->assertJsonStructure(SongResource::CURSOR_PAGINATION_JSON_STRUCTURE);

                $allIds = array_merge($allIds, collect($r->json('data'))->pluck('id')->all());
                $cursor = $r->json('meta.next_cursor');
            }

            self::assertCount(60, $allIds, "sort={$sort} returned wrong total");
            self::assertCount(60, array_unique($allIds), "sort={$sort} returned duplicates");
        }
    }

    #[Test]
    public function indexSortedByFavoriteScopesToCurrentUser(): void
    {
        $user = create_user();
        $other = create_user();

        Song::factory()->createOne(['title' => 'Unfavorited']);
        $mine = Song::factory()->createOne(['title' => 'Mine']);
        $theirs = Song::factory()->createOne(['title' => 'Theirs']);

        Favorite::factory()->for($user)->for($mine, 'favoriteable')->createOne();
        Favorite::factory()->for($other)->for($theirs, 'favoriteable')->createOne();

        $descIds = $this->getAs('api/songs?sort=favorite&order=desc', $user)->json('data.*.id');

        // current user's favorited song comes first; other user's favorite is invisible to this sort
        self::assertSame($mine->id, $descIds[0]);
    }

    #[Test]
    public function indexSortedByRatingScopesToCurrentUser(): void
    {
        $user = create_user();
        $other = create_user();

        $low = Song::factory()->createOne(['title' => 'Low']);
        $high = Song::factory()->createOne(['title' => 'High']);
        $unrated = Song::factory()->createOne(['title' => 'Unrated']);

        Rating::factory()->for($user)->for($low, 'rateable')->createOne(['rating' => 2]);
        Rating::factory()->for($user)->for($high, 'rateable')->createOne(['rating' => 5]);
        Rating::factory()->for($other)->for($unrated, 'rateable')->createOne(['rating' => 5]);

        $descIds = $this->getAs('api/songs?sort=rating&order=desc', $user)->json('data.*.id');

        self::assertSame($high->id, $descIds[0]);
        self::assertSame($low->id, $descIds[1]);
        self::assertSame($unrated->id, $descIds[2]);

        $ascIds = $this->getAs('api/songs?sort=rating&order=asc', $user)->json('data.*.id');

        self::assertSame($unrated->id, $ascIds[0]);
        self::assertSame($low->id, $ascIds[1]);
        self::assertSame($high->id, $ascIds[2]);
    }

    #[Test]
    public function show(): void
    {
        $song = Song::factory()->createOne();

        $this->getAs("api/songs/{$song->id}")->assertJsonStructure(SongResource::JSON_STRUCTURE);
    }

    #[Test]
    public function showIncludesTheAlbumSmallCover(): void
    {
        $album = Album::factory()->createOne(['cover' => 'cover.webp', 'small_cover' => 'small.webp']);
        $song = Song::factory()->for($album)->createOne();

        $this->getAs("api/songs/{$song->id}")->assertJsonPath('album_small_cover', image_storage_url('small.webp'));
    }

    #[Test]
    public function showFallsBackToTheFullAlbumCoverWithoutASmallCover(): void
    {
        $album = Album::factory()->createOne(['cover' => 'cover.webp', 'small_cover' => null]);
        $song = Song::factory()->for($album)->createOne();

        $this->getAs("api/songs/{$song->id}")->assertJsonPath('album_small_cover', image_storage_url('cover.webp'));
    }

    #[Test]
    public function showIncludesTheMusicBrainzIdentifier(): void
    {
        $song = Song::factory()->createOne(['mbid' => '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d']);

        $this->getAs("api/songs/{$song->id}")->assertJsonPath('mbid', '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d');
    }

    #[Test]
    public function showOmitsTheMusicBrainzIdentifierWhenMusicBrainzIsDisabled(): void
    {
        config(['koel.services.musicbrainz.enabled' => false]);
        $song = Song::factory()->createOne(['mbid' => '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d']);

        $this->getAs("api/songs/{$song->id}")->assertJsonMissingPath('mbid');
    }

    #[Test]
    public function destroy(): void
    {
        Bus::fake();
        Dispatcher::expects('dispatch')->with(DeleteSongFilesJob::class);

        $songs = Song::factory()->createMany(2);

        $this->deleteAs('api/songs', ['songs' => $songs->modelKeys()], create_admin())->assertNoContent();

        $songs->each($this->assertModelMissing(...));
    }

    #[Test]
    public function unauthorizedDelete(): void
    {
        Bus::fake();
        $songs = Song::factory()->createMany(2);

        Dispatcher::expects('dispatch')->never();

        $this->deleteAs('api/songs', ['songs' => $songs->modelKeys()])->assertForbidden();

        $songs->each($this->assertModelExists(...));
    }

    #[Test]
    public function singleUpdateAllInfoNoCompilation(): void
    {
        $song = Song::factory()->createOne();

        $this->putAs(
            '/api/songs',
            [
                'songs' => [$song->id],
                'data' => [
                    'title' => 'Foo Bar',
                    'artist_name' => 'John Cena',
                    'album_name' => 'One by One',
                    'lyrics' => 'Lorem ipsum dolor sic amet.',
                    'track' => 1,
                    'disc' => 2,
                ],
            ],
            create_admin(),
        )->assertOk();

        /** @var Artist|null $artist */
        $artist = Artist::query()->where('name', 'John Cena')->first();
        self::assertNotNull($artist);

        /** @var Album|null $album */
        $album = Album::query()->where('name', 'One by One')->first();
        self::assertNotNull($album);

        $this->assertDatabaseHas(Song::class, [
            'id' => $song->id,
            'album_id' => $album->id,
            'lyrics' => 'Lorem ipsum dolor sic amet.',
            'track' => 1,
            'disc' => 2,
        ]);
    }

    #[Test]
    public function singleUpdateSomeInfoNoCompilation(): void
    {
        $song = Song::factory()->createOne();

        $originalArtistId = $song->artist->id;

        $this->putAs(
            '/api/songs',
            [
                'songs' => [$song->id],
                'data' => [
                    'title' => '',
                    'artist_name' => '',
                    'album_name' => 'One by One',
                    'lyrics' => 'Lorem ipsum dolor sic amet.',
                    'track' => 1,
                ],
            ],
            create_admin(),
        )->assertOk();

        // We don't expect the song's artist to change
        self::assertSame($originalArtistId, $song->refresh()->artist->id);

        // But we expect a new album to be created for this artist and contain this song
        self::assertSame('One by One', $song->album->name);
    }

    #[Test]
    public function multipleUpdateNoCompilation(): void
    {
        $songIds = Song::factory()->createMany(2)->modelKeys();

        $this->putAs(
            '/api/songs',
            [
                'songs' => $songIds,
                'data' => [
                    'title' => null,
                    'artist_name' => 'John Cena',
                    'album_name' => 'One by One',
                    'lyrics' => null,
                    'track' => 9999,
                ],
            ],
            create_admin(),
        )->assertOk();

        /** @var Collection<array-key, Song> $songs */
        $songs = Song::query()->whereIn('id', $songIds)->get();

        // All of these songs must now belong to a new album and artist set
        self::assertSame('One by One', $songs[0]->album->name);
        self::assertSame($songs[0]->album_id, $songs[1]->album_id);

        self::assertSame('John Cena', $songs[0]->artist->name);
        self::assertSame($songs[0]->artist_id, $songs[1]->artist_id);

        // Since the lyrics and title were not set, they should be left unchanged
        self::assertNotSame($songs[0]->title, $songs[1]->title);
        self::assertNotSame($songs[0]->lyrics, $songs[1]->lyrics);

        self::assertSame(9999, $songs[0]->track);
        self::assertSame(9999, $songs[1]->track);
    }

    #[Test]
    public function multipleUpdateCreatingNewAlbumsAndArtists(): void
    {
        $originalSongs = Song::factory()->createMany(2);
        $originalSongIds = $originalSongs->modelKeys();
        $originalAlbumNames = $originalSongs->pluck('album.name')->all();
        $originalAlbumIds = $originalSongs->pluck('album_id')->all();

        $this->putAs(
            '/api/songs',
            [
                'songs' => $originalSongIds,
                'data' => [
                    'title' => 'Foo Bar',
                    'artist_name' => 'John Cena',
                    'album_name' => '',
                    'lyrics' => 'Lorem ipsum dolor sic amet.',
                    'track' => 1,
                ],
            ],
            create_admin(),
        )->assertOk();

        $songs = Song::query()->whereIn('id', $originalSongIds)->get()->orderByArray($originalSongIds);

        // Even though the album name doesn't change, a new artist should have been created
        // and thus, a new album with the same name was created as well.
        collect([0, 1])->each(static function (int $i) use ($songs, $originalAlbumNames, $originalAlbumIds): void {
            self::assertSame($songs[$i]->album->name, $originalAlbumNames[$i]);
            self::assertNotSame($songs[$i]->album_id, $originalAlbumIds[$i]);
        });

        // And of course, the new artist is...
        self::assertSame('John Cena', $songs[0]->artist->name); // JOHN CENA!!!
        self::assertSame('John Cena', $songs[1]->artist->name); // And... JOHN CENAAAAAAAAAAA!!!
    }

    #[Test]
    public function singleUpdateAllInfoWithCompilation(): void
    {
        $song = Song::factory()->createOne();

        $this->putAs(
            '/api/songs',
            [
                'songs' => [$song->id],
                'data' => [
                    'title' => 'Foo Bar',
                    'artist_name' => 'John Cena',
                    'album_name' => 'One by One',
                    'album_artist_name' => 'John Lennon',
                    'lyrics' => 'Lorem ipsum dolor sic amet.',
                    'track' => 1,
                    'disc' => 2,
                ],
            ],
            create_admin(),
        )->assertOk();

        /** @var Album $album */
        $album = Album::query()->where('name', 'One by One')->first();

        /** @var Artist $albumArtist */
        $albumArtist = Artist::query()->where('name', 'John Lennon')->first();

        /** @var Artist $artist */
        $artist = Artist::query()->where('name', 'John Cena')->first();

        $this->assertDatabaseHas(Song::class, [
            'id' => $song->id,
            'artist_id' => $artist->id,
            'album_id' => $album->id,
            'lyrics' => 'Lorem ipsum dolor sic amet.',
            'track' => 1,
            'disc' => 2,
        ]);

        self::assertTrue($album->artist->is($albumArtist));
    }

    #[Test]
    public function clearingTheAlbumArtistTurnsACompilationSongIntoANormalOne(): void
    {
        $song = $this->createCompilationSong();

        $this->putAs(
            '/api/songs',
            ['songs' => [$song->id], 'data' => ['album_artist_name' => '']],
            create_admin(),
        )->assertOk();

        $song->refresh();

        self::assertFalse($song->album_artist->is_various);
        self::assertTrue($song->album_artist->is($song->artist));
    }

    #[Test]
    public function leavingOutTheAlbumArtistKeepsACompilationSongAsIs(): void
    {
        $song = $this->createCompilationSong();

        $this->putAs('/api/songs', ['songs' => [$song->id], 'data' => ['track' => 5]], create_admin())->assertOk();

        self::assertTrue($song->refresh()->album_artist->is_various);
    }

    private function createCompilationSong(): Song
    {
        $compilation = Album::factory()->for(Artist::factory()->createOne([
            'name' => Artist::VARIOUS_NAME,
        ]))->createOne();

        return Song::factory()->for($compilation)->for(Artist::factory()->createOne())->createOne();
    }

    #[Test]
    public function updateSingleSongWithEmptyTrackAndDisc(): void
    {
        $song = Song::factory()->createOne([
            'track' => 12,
            'disc' => 2,
        ]);

        $this->putAs(
            '/api/songs',
            [
                'songs' => [$song->id],
                'data' => [
                    'track' => null,
                    'disc' => null,
                ],
            ],
            create_admin(),
        )->assertOk();

        $song->refresh();

        self::assertSame(0, $song->track);
        self::assertSame(1, $song->disc);
    }

    #[Test]
    public function keepEachSongsYearAndDiscWhenEditingSeveralSongs(): void
    {
        $songs = Song::factory()->createMany([['year' => 1999, 'disc' => 2], ['year' => 2005, 'disc' => 3]]);

        $this->putAs(
            '/api/songs',
            [
                'songs' => $songs->modelKeys(),
                'data' => [
                    'genre' => 'Rock',
                    'year' => null,
                    'disc' => null,
                ],
            ],
            create_admin(),
        )->assertOk();

        self::assertSame([1999, 2005], $songs->map(static fn (Song $song) => $song->refresh()->year)->all());
        self::assertSame([2, 3], $songs->map(static fn (Song $song) => $song->disc)->all());
    }

    #[Test]
    public function clearTheYearOfASingleSong(): void
    {
        $song = Song::factory()->createOne(['year' => 2001]);

        $this->putAs(
            '/api/songs',
            [
                'songs' => [$song->id],
                'data' => [
                    'year' => '',
                ],
            ],
            create_admin(),
        )->assertOk();

        self::assertNull($song->refresh()->year);
    }

    #[Test]
    public function hideLoudnessWithoutKoelPlus(): void
    {
        $song = Song::factory()->createOne();
        SongAnalysis::factory()->for($song)->createOne();

        $this->getAs("api/songs/{$song->id}")->assertJsonMissingPath('loudness')->assertJsonMissingPath('true_peak');
    }
}
