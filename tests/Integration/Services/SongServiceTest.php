<?php

declare(strict_types=1);

namespace Tests\Integration\Services;

use App\Events\LibraryChanged;
use App\Facades\Dispatcher;
use App\Jobs\DeleteSongFilesJob;
use App\Jobs\DeleteTranscodeFilesJob;
use App\Jobs\ExtractSongFolderStructureJob;
use App\Jobs\GenerateAlbumSmallCoverJob;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Folder;
use App\Models\Genre;
use App\Models\Setting;
use App\Models\Song;
use App\Models\Tag;
use App\Models\Transcode;
use App\Observers\AlbumObserver;
use App\Services\AlbumService;
use App\Services\LibrarySummaryService;
use App\Services\Scanners\FileScanner;
use App\Services\SongService;
use App\Values\Scanning\ScanConfiguration;
use App\Values\Scanning\ScanInformation;
use App\Values\Song\SongUpdateData;
use Closure;
use Illuminate\Contracts\Cache\Lock;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Event;
use Illuminate\Support\Facades\File;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use RuntimeException;
use Tests\TestCase;

use function Tests\create_admin;
use function Tests\create_user;
use function Tests\sandbox_path;
use function Tests\test_path;

class SongServiceTest extends TestCase
{
    private SongService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(SongService::class);

        $user = create_user();
        $this->actingAs($user);

        Setting::set('media_path', $this->mediaPath);
    }

    #[Test]
    public function updateSingleSong(): void
    {
        $song = Song::factory()->createOne();

        $data = SongUpdateData::make(albumArtistName: 'Queen', disc: 1, lyrics: 'Is this the real life?');

        $result = $this->service->updateSongs([$song->id], $data);
        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        self::assertCount(1, $result->updatedSongs);
        self::assertEquals(1, $updatedSong->disc);
        self::assertEquals(0, $updatedSong->track);
        self::assertEquals('Is this the real life?', $updatedSong->lyrics);
        self::assertEquals('', $updatedSong->genre);
        self::assertEquals('Queen', $updatedSong->album_artist->name);
        // We changed the album artist name, so the old album should have been removed
        self::assertCount(1, $result->removedAlbumIds);
    }

    #[Test]
    public function updateSingleSongWithAlbumChanged(): void
    {
        $song = Song::factory()->createOne();
        $artist = $song->artist;
        $album = $song->album;

        $data = SongUpdateData::make(albumName: 'New Album');

        $result = $this->service->updateSongs([$song->id], $data);

        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        self::assertTrue($updatedSong->artist->is($artist));
        self::assertFalse($updatedSong->album->is($album));
        self::assertSame('New Album', $updatedSong->album->name);
        self::assertSame('New Album', $updatedSong->album_name);

        // The old album should have been removed
        self::assertCount(1, $result->removedAlbumIds);
        self::assertSame($album->id, $result->removedAlbumIds->first());
    }

    #[Test]
    public function updateSongsDeletesTheTagsOfTheAlbumsItRemoves(): void
    {
        $song = Song::factory()->createOne();
        $tag = Tag::factory()->createOne();
        $tag->albums()->attach($song->album);

        $this->service->updateSongs([$song->id], SongUpdateData::make(albumName: 'New Album'));

        $this->assertModelMissing($tag);
    }

    #[Test]
    public function fillTheCoverOfTheAlbumAnEditMovesASongInto(): void
    {
        $song = Song::factory()->createOne();
        $previousAlbum = $song->album;

        $this
            ->mock(AlbumService::class)
            ->expects('fillMissingCoverFromEditedSong')
            ->withArgs(
                static fn (Album $album, Song $edited, Album $previous): bool => (
                    $album->name === 'New Album'
                    && $edited->is($song)
                    && $previous->is($previousAlbum)
                ),
            );

        app(SongService::class)->updateSongs([$song->id], SongUpdateData::make(albumName: 'New Album'));
    }

    #[Test]
    public function leaveTheCoverAloneWhenAnEditKeepsTheAlbum(): void
    {
        $artist = Artist::factory()->createOne();
        $album = Album::factory()->for($artist)->for($artist->user)->createOne();
        $song = Song::factory()->for($album)->for($artist)->createOne();

        $this->mock(AlbumService::class)->expects('fillMissingCoverFromEditedSong')->never();

        app(SongService::class)->updateSongs([$song->id], SongUpdateData::make(title: 'New Title'));
    }

    #[Test]
    public function updateSongWithArtistChanged(): void
    {
        $song = Song::factory()->createOne();
        $artist = $song->artist;
        $album = $song->album;
        $albumName = $song->album->name;

        $data = SongUpdateData::make(artistName: 'New Artist');

        $result = $this->service->updateSongs([$song->id], $data);

        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        self::assertFalse($updatedSong->artist->is($artist));
        self::assertSame('New Artist', $updatedSong->artist->name);
        self::assertSame('New Artist', $updatedSong->artist_name);

        // The album changes to a new one with the same name
        self::assertFalse($updatedSong->album->is($album));
        self::assertTrue($updatedSong->album->artist->is($updatedSong->artist));
        self::assertSame($albumName, $updatedSong->album->name);

        // Old album and artist should have been removed
        self::assertCount(1, $result->removedAlbumIds);
        self::assertCount(1, $result->removedArtistIds);
        self::assertSame($album->id, $result->removedAlbumIds->first());
        self::assertSame($artist->id, $result->removedArtistIds->first());
    }

    #[Test]
    public function updateSongRemovesItsEmptiedGenre(): void
    {
        $genre = Genre::factory()->createOne(['name' => 'Rock']);
        $song = Song::factory()->hasAttached($genre)->createOne();

        $result = $this->service->updateSongs([$song->id], SongUpdateData::make(genre: ''));

        $this->assertModelMissing($genre);
        self::assertSame([$genre->public_id], $result->removedGenreIds->all());
    }

    #[Test]
    public function updateSongKeepsAGenreOtherSongsStillUse(): void
    {
        $genre = Genre::factory()->createOne(['name' => 'Rock']);
        $song = Song::factory()->hasAttached($genre)->createOne();
        Song::factory()->hasAttached($genre)->createOne();

        $result = $this->service->updateSongs([$song->id], SongUpdateData::make(genre: ''));

        $this->assertModelExists($genre);
        self::assertCount(0, $result->removedGenreIds);
    }

    #[Test]
    public function updateMultipleSongsTrackProvided(): void
    {
        $song1 = Song::factory()->createOne(['track' => 1]);
        $song2 = Song::factory()->createOne(['track' => 2]);

        $data = SongUpdateData::make(
            artistName: 'Queen',
            albumArtistName: 'New Album Artist',
            track: 5,
            disc: 2,
            genre: 'Pop',
            year: 2023,
            lyrics: 'Is this the real life?',
        );

        $result = $this->service->updateSongs([$song1->id, $song2->id], $data);

        self::assertCount(2, $result->updatedSongs);

        /** @var Song $updatedSong */
        foreach ($result->updatedSongs as $updatedSong) {
            self::assertEquals(2, $updatedSong->disc);
            self::assertEquals(5, $updatedSong->track);
            self::assertSame(2023, $updatedSong->year);
            self::assertEquals('Is this the real life?', $updatedSong->lyrics);
            self::assertEquals('Pop', $updatedSong->genre);
            self::assertSame('New Album Artist', $updatedSong->album_artist->name);
            self::assertSame('Queen', $updatedSong->artist_name);
        }
    }

    #[Test]
    public function updateMultipleTracksWithoutProvidingTrack(): void
    {
        $song1 = Song::factory()->createOne(['track' => 1, 'disc' => 1]);
        $song2 = Song::factory()->createOne(['track' => 2, 'disc' => 1]);

        $data = SongUpdateData::make(artistName: 'Queen', genre: 'Rock', lyrics: 'Is this the real life?');

        $result = $this->service->updateSongs([$song1->id, $song2->id], $data);

        $updatedSongs = $result->updatedSongs;
        self::assertCount(2, $updatedSongs);

        $updatedSongs->each(static function (Song $song): void {
            self::assertEquals(1, $song->disc);
            self::assertEquals('Is this the real life?', $song->lyrics);
            self::assertEquals('Rock', $song->genre);
            self::assertEquals('Queen', $song->artist_name);
            self::assertEquals('Queen', $song->artist->name);
        });

        self::assertEquals(1, $updatedSongs[0]->track);
        self::assertEquals(2, $updatedSongs[1]->track);
    }

    #[Test]
    public function deleteSongs(): void
    {
        $songs = Song::factory()->createMany(2);

        Dispatcher::expects('dispatch')
            ->with(DeleteSongFilesJob::class)
            ->andReturnUsing(static function (DeleteSongFilesJob $job) use ($songs): void {
                self::assertEqualsCanonicalizing(
                    $job->files->pluck('location')->toArray(),
                    $songs->pluck('path')->toArray(),
                );
            });

        Dispatcher::expects('dispatch')->with(DeleteTranscodeFilesJob::class)->never();

        $this->service->deleteSongs($songs->pluck('id')->toArray());
        $songs->each(fn (Song $song) => $this->assertDatabaseMissing(Song::class, ['id' => $song->id]));
    }

    #[Test]
    public function deleteSongsRemovesThemFromTheSearchIndex(): void
    {
        File::ensureDirectoryExists(sandbox_path('search-indexes'));

        config([
            'scout.driver' => 'tntsearch',
            'scout.tntsearch.storage' => sandbox_path('search-indexes'),
        ]);

        Dispatcher::shouldReceive('dispatch');
        $songs = Song::factory()->state(['title' => 'Bohemian Rhapsody'])->createMany(2);

        self::assertEqualsCanonicalizing($songs->modelKeys(), Song::search('Bohemian')->keys()->all());

        $this->service->deleteSongs($songs->modelKeys());

        self::assertEmpty(Song::search('Bohemian')->keys());
    }

    #[Test]
    public function deleteSongsByUserPrunesTheLibraryOnce(): void
    {
        Event::fake(LibraryChanged::class);
        Dispatcher::shouldReceive('dispatch');

        $album = Album::factory()->createOne();
        Song::factory()->for($album)->createMany(501);

        $this->service->deleteSongsByUser($album->user);

        self::assertSame(0, Song::query()->count());
        Event::assertDispatchedTimes(LibraryChanged::class, 1);
    }

    #[Test]
    public function deleteSongsRemovesTheirEmptyAlbumsAndArtistsRightAway(): void
    {
        Event::fake(LibraryChanged::class);
        Dispatcher::shouldReceive('dispatch');

        $emptiedAlbum = Album::factory()->createOne();
        $deletedSong = Song::factory()->for($emptiedAlbum)->for($emptiedAlbum->artist)->createOne();
        $keptAlbum = Album::factory()->createOne();
        $deletedSongWithSibling = Song::factory()->for($keptAlbum)->for($keptAlbum->artist)->createOne();
        Song::factory()->for($keptAlbum)->for($keptAlbum->artist)->createOne();

        $this->service->deleteSongs([$deletedSong->id, $deletedSongWithSibling->id]);

        $this->assertModelMissing($emptiedAlbum);
        $this->assertModelMissing($emptiedAlbum->artist);
        $this->assertModelExists($keptAlbum);
        $this->assertModelExists($keptAlbum->artist);
    }

    #[Test]
    public function deleteSongsRemovesTheirEmptyGenres(): void
    {
        Event::fake(LibraryChanged::class);
        Dispatcher::shouldReceive('dispatch');

        $genre = Genre::factory()->createOne();
        $song = Song::factory()->hasAttached($genre)->createOne();

        $this->service->deleteSongs([$song->id]);

        $this->assertModelMissing($genre);
    }

    #[Test]
    public function deleteSongsRemovesTheirEmptyTags(): void
    {
        Event::fake(LibraryChanged::class);
        Dispatcher::shouldReceive('dispatch');

        [$song, $otherSong] = Song::factory()->createMany(2);
        $emptiedTag = Tag::factory()->createOne();
        $emptiedTag->songs()->attach($song);
        $keptTag = Tag::factory()->createOne();
        $keptTag->songs()->attach([$song->id, $otherSong->id]);

        $this->service->deleteSongs([$song->id]);

        $this->assertModelMissing($emptiedTag);
        $this->assertModelExists($keptTag);
    }

    #[Test]
    public function deleteSongsRemovesTheEmptyAlbumArtistOfACompilation(): void
    {
        Event::fake(LibraryChanged::class);
        Dispatcher::shouldReceive('dispatch');

        $compilation = Album::factory()->createOne();
        $albumArtist = $compilation->artist;
        $trackArtist = Artist::factory()->createOne();
        $song = Song::factory()->for($compilation)->for($trackArtist)->createOne();

        $this->service->deleteSongs([$song->id]);

        $this->assertModelMissing($albumArtist);
        $this->assertModelMissing($trackArtist);
    }

    #[Test]
    public function deleteSongsRefreshesTheSongCount(): void
    {
        $user = create_user();
        $songs = Song::factory()->createMany(2);
        $librarySummaryService = app(LibrarySummaryService::class);
        Dispatcher::shouldReceive('dispatch');

        self::assertSame(2, $librarySummaryService->getSongCount($user));

        $this->service->deleteSongs($songs->modelKeys());

        self::assertSame(0, $librarySummaryService->getSongCount($user));
    }

    #[Test]
    public function updatingGenreRefreshesTheGenreSummaries(): void
    {
        $user = create_user();
        $song = Song::factory()->createOne();
        $librarySummaryService = app(LibrarySummaryService::class);

        self::assertSame(Genre::NO_GENRE_NAME, $librarySummaryService->getGenreSummaries($user)->sole()->name);

        $this->service->updateSongs([$song->id], SongUpdateData::make(genre: 'Rock'));

        self::assertSame('Rock', $librarySummaryService->getGenreSummaries($user)->sole()->name);
    }

    #[Test]
    public function deleteSongsWithTranscodes(): void
    {
        $transcodes = Transcode::factory()->createMany(2);
        $songs = $transcodes->map(static fn (Transcode $transcode) => $transcode->song);

        Dispatcher::expects('dispatch')
            ->with(DeleteSongFilesJob::class)
            ->andReturnUsing(static function (DeleteSongFilesJob $job) use ($songs): void {
                self::assertEqualsCanonicalizing(
                    $job->files->pluck('location')->toArray(),
                    $songs->pluck('path')->toArray(),
                );
            });

        Dispatcher::expects('dispatch')
            ->with(DeleteTranscodeFilesJob::class)
            ->andReturnUsing(static function (DeleteTranscodeFilesJob $job) use ($transcodes): void {
                self::assertEqualsCanonicalizing(
                    $job->files->pluck('location')->toArray(),
                    $transcodes->pluck('location')->toArray(),
                );
            });

        $this->service->deleteSongs($transcodes->pluck('song_id')->toArray());

        $transcodes->each(function (Transcode $transcode): void {
            $this->assertDatabaseMissing(Song::class, ['id' => $transcode->song_id]);
            $this->assertDatabaseMissing(Transcode::class, ['id' => $transcode->id]);
        });
    }

    #[Test]
    public function rescanDoesNotExtractFolderStructureForSongAlreadyInFolder(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class)->never();

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = Song::factory()->for(Folder::factory())->createOne(['path' => $info->path]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $song->owner, force: true));
    }

    #[Test]
    public function createFromScanStoresMusicBrainzIds(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $info = app(FileScanner::class)->scan(test_path('songs/full-vorbis-comments.flac'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertSame('11111111-1111-1111-1111-111111111111', $song->mbid);
        self::assertSame('22222222-2222-2222-2222-222222222222', $song->album->mbid);
        self::assertSame('33333333-3333-3333-3333-333333333333', $song->artist->mbid);
    }

    #[Test]
    public function createFromScanKeepsExistingAlbumAndArtistMusicBrainzIds(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $owner = create_admin();

        $artist = Artist::getOrCreate($owner, 'Koel');
        $artist->update(['mbid' => 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa']);

        $album = Album::getOrCreate($artist, 'Koel Testing Vol. 1');
        $album->update(['mbid' => 'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb']);

        $info = app(FileScanner::class)->scan(test_path('songs/full-vorbis-comments.flac'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        self::assertSame('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', $song->artist->mbid);
        self::assertSame('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', $song->album->mbid);
        self::assertSame('11111111-1111-1111-1111-111111111111', $song->mbid);
    }

    #[Test]
    public function createFromScanDoesNotStampTheAlbumArtistIdOnTheSongArtist(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        // The file credits the same name as both artist and album artist, so both resolve to one row.
        // Its artist identifier must win over the album artist's.
        $info = app(FileScanner::class)->scan(test_path('songs/full-vorbis-comments.flac'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertTrue($song->artist->is($song->album_artist));
        self::assertSame('33333333-3333-3333-3333-333333333333', $song->artist->mbid);
    }

    #[Test]
    public function createFromScanLeavesMusicBrainzIdsEmptyForUntaggedFile(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertNull($song->mbid);
        self::assertNull($song->album->mbid);
        self::assertNull($song->artist->mbid);
    }

    #[Test]
    public function createOrUpdateFromScan(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));
        self::assertInstanceOf(Song::class, $song);

        self::assertArraySubset(
            [
                'title' => 'Amet',
                'track' => 5,
                'disc' => 3,
                'lyrics' => "Foo\rbar",
                'mtime' => filemtime(test_path('songs/full.mp3')),
                'year' => 2015,
                'is_public' => false,
                'artist_name' => 'Koel',
                'album_name' => 'Koel Testing Vol. 1',
                'file_size' => 72_081,
            ],
            $song->getAttributes(),
        );

        self::assertSame(2015, $song->album->year);
    }

    #[Test]
    public function createFromScanNumbersVinylTracksInLabelOrder(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));

        $songs = collect(['B1', 'A10', 'A2'])->mapWithKeys(function (string $label) use ($info, $owner): array {
            $info->path = "/vinyl/$label.mp3";
            $info->trackLabel = $label;
            $info->track = 99;

            return [$label => $this->service->createOrUpdateSongFromScan(
                $info,
                ScanConfiguration::make(owner: $owner),
            )];
        });

        self::assertSame(1, $songs['A2']->track);
        self::assertSame(2, $songs['A10']->refresh()->track);
        self::assertSame(3, $songs['B1']->refresh()->track);
    }

    #[Test]
    public function rescanIgnoringTrackKeepsTheCurrentTrackLabel(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));
        $song->update(['track_label' => 'A1']);

        $info->trackLabel = 'B2';

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['track'],
            force: true,
        ));

        self::assertSame('A1', $song->refresh()->track_label);
    }

    #[Test]
    public function createFromScanUsesTheTitleSortTag(): void
    {
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $info->title = 'The Song';
        $info->titleSort = 'Tagged Sort Title';

        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertSame('Tagged Sort Title', $song->title_sort);
    }

    #[Test]
    public function createFromScanMovesTheLeadingArticleWithoutATitleSortTag(): void
    {
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $info->title = 'The Song';
        $info->titleSort = null;

        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertSame('Song, The', $song->title_sort);
    }

    #[Test]
    public function rescanOnlyTheTitleSortUsesTheEditedTitle(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $info->title = 'The Song';
        $info->titleSort = 'Tagged Sort Title';

        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));
        $song->update(['title' => 'An Edited Song']);

        $info->titleSort = null;

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ScanConfiguration::resolveIgnoredTags([], ['title_sort']),
            force: true,
        ));

        $song->refresh();

        self::assertSame('An Edited Song', $song->title);
        self::assertSame('Edited Song, An', $song->title_sort);
    }

    #[Test]
    public function rescanIgnoringTrackKeepsTheCurrentTrackNumberOfAVinylTrack(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $info->trackLabel = 'A2';
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));
        $song->update(['track' => 5]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['track'],
            force: true,
        ));

        self::assertSame(5, $song->refresh()->track);
    }

    #[Test]
    public function updatingTheTrackNumberClearsTheVinylTrackLabel(): void
    {
        $song = Song::factory()->createOne(['track' => 2, 'track_label' => 'A2']);

        $this->service->updateSongs([$song->id], SongUpdateData::make(track: 5));

        self::assertSame(5, $song->refresh()->track);
        self::assertNull($song->track_label);
    }

    #[Test]
    public function updatingOtherFieldsKeepsTheVinylTrackLabel(): void
    {
        $song = Song::factory()->createOne(['track' => 2, 'track_label' => 'A2']);

        $this->service->updateSongs([$song->id], SongUpdateData::make(track: 2, year: 1999));

        self::assertSame('A2', $song->refresh()->track_label);
    }

    #[Test]
    public function createANewSongOnlyOnceWhenAnotherScanCreatesItWhileWaiting(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $songCreatedByTheOtherScan = null;

        $lock = Mockery::mock(Lock::class);
        $lock->expects('block')->andReturnUsing(static function (int $seconds, Closure $callback) use (
            $info,
            $owner,
            &$songCreatedByTheOtherScan,
        ) {
            $songCreatedByTheOtherScan = Song::factory()->for($owner, 'owner')->createOne(['path' => $info->path]);

            return $callback();
        });
        Cache::partialMock()->expects('lock')->andReturn($lock);

        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        self::assertTrue($songCreatedByTheOtherScan->is($song));
        self::assertSame(1, Song::query()->where('path', $info->path)->count());
    }

    #[Test]
    public function updateAKnownSongWithoutLocking(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        Song::factory()->for($owner, 'owner')->createOne(['path' => $info->path, 'mtime' => 0]);
        Cache::partialMock()->expects('lock')->never();

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));
    }

    #[Test]
    public function creatingOrUpdatingFromScanSetsAlbumReleaseYearIfApplicable(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $owner = create_admin();
        $artist = Artist::factory(['name' => 'Koel'])->for($owner)->create();
        $album = Album::factory([
            'name' => 'Koel Testing Vol. 1',
            'year' => null,
        ])->for($owner)->for($artist)->create();

        self::assertNull($album->year);

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        self::assertSame(2015, $album->refresh()->year);
    }

    #[Test]
    public function requestTheSmallCoverOfANewAlbumOnlyOnce(): void
    {
        $this->app->forgetInstance(AlbumObserver::class);
        $owner = create_admin();
        $artist = Artist::factory(['name' => 'Koel'])->for($owner)->create();
        $albumWithoutYear = Album::factory()->for($owner)->for($artist);
        $albumWithoutYear->createOne(['name' => 'Koel Testing Vol. 1', 'year' => null, 'cover' => '']);

        $dispatchedJobs = [];
        $recordJob = static function (object $job) use (&$dispatchedJobs): void {
            $dispatchedJobs[] = $job;
        };
        Dispatcher::shouldReceive('dispatch')->andReturnUsing($recordJob);

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        self::assertCount(1, array_filter(
            $dispatchedJobs,
            static fn (object $job): bool => $job instanceof GenerateAlbumSmallCoverJob,
        ));
    }

    #[Test]
    public function creatingOrUpdatingFromScanSetsAlbumReleaseYearIfItAlreadyExists(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $owner = create_admin();
        $artist = Artist::factory(['name' => 'Koel'])->for($owner)->create();
        $album = Album::factory([
            'name' => 'Koel Testing Vol. 1',
            'year' => 2018,
        ])->for($owner)->for($artist)->create();

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        self::assertTrue($song->album->is($album));

        self::assertSame(2018, $album->refresh()->year);
    }

    #[Test]
    public function scanContinuesWhenCoverArtExtractionFails(): void
    {
        Dispatcher::expects('dispatch')->with(ExtractSongFolderStructureJob::class);

        $albumService = Mockery::mock(AlbumService::class);
        $albumService->shouldReceive('storeAlbumCover')->andThrow(new RuntimeException('DecoderException'));
        $albumService->shouldReceive('trySetAlbumCoverFromDirectory');
        $this->app->instance(AlbumService::class, $albumService);

        $this->service = app(SongService::class);

        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: create_admin()));

        self::assertSame('Amet', $song->title);
    }

    #[Test]
    public function updateCompilationSongPreservesAlbumArtist(): void
    {
        $user = create_user();
        $this->actingAs($user);

        $variousArtist = Artist::getOrCreate($user, Artist::VARIOUS_NAME);
        $songArtist = Artist::getOrCreate($user, 'Dark Tranquillity');
        $album = Album::getOrCreate($variousArtist, 'A Tribute To The Four Horsemen');

        $song = Song::factory()->for($user, 'owner')->createOne([
            'artist_id' => $songArtist->id,
            'artist_name' => $songArtist->name,
            'album_id' => $album->id,
            'album_name' => $album->name,
            'track' => 1,
        ]);

        // Edit the song without providing album artist (as the UI does)
        $data = SongUpdateData::make(track: 5);
        $result = $this->service->updateSongs([$song->id], $data);

        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        // The album artist should still be "Various Artists", not "Dark Tranquillity"
        self::assertSame(Artist::VARIOUS_NAME, $updatedSong->album_artist->name);
        self::assertTrue($updatedSong->album->is($album));
        self::assertSame(5, $updatedSong->track);
    }

    #[Test]
    public function updateCompilationSongArtistPreservesAlbumArtist(): void
    {
        $user = create_user();
        $this->actingAs($user);

        $variousArtist = Artist::getOrCreate($user, Artist::VARIOUS_NAME);
        $songArtist = Artist::getOrCreate($user, 'Dark Tranquillity');
        $album = Album::getOrCreate($variousArtist, 'A Tribute To The Four Horsemen');

        $song = Song::factory()->for($user, 'owner')->createOne([
            'artist_id' => $songArtist->id,
            'artist_name' => $songArtist->name,
            'album_id' => $album->id,
            'album_name' => $album->name,
        ]);

        // Change the song artist — compilation album artist should be preserved
        $data = SongUpdateData::make(artistName: 'Sonata Arctica');
        $result = $this->service->updateSongs([$song->id], $data);

        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        self::assertSame('Sonata Arctica', $updatedSong->artist->name);
        self::assertSame(Artist::VARIOUS_NAME, $updatedSong->album_artist->name);
        self::assertTrue($updatedSong->album->is($album));
    }

    #[Test]
    public function updateMultipleCompilationSongsPreservesAlbumArtist(): void
    {
        $user = create_user();
        $this->actingAs($user);

        $variousArtist = Artist::getOrCreate($user, Artist::VARIOUS_NAME);
        $album = Album::getOrCreate($variousArtist, 'A Tribute To The Four Horsemen');

        $song1 = Song::factory()->for($user, 'owner')->createOne([
            'artist_id' => Artist::getOrCreate($user, 'Dark Tranquillity')->id,
            'artist_name' => 'Dark Tranquillity',
            'album_id' => $album->id,
            'album_name' => $album->name,
        ]);

        $song2 = Song::factory()->for($user, 'owner')->createOne([
            'artist_id' => Artist::getOrCreate($user, 'Sonata Arctica')->id,
            'artist_name' => 'Sonata Arctica',
            'album_id' => $album->id,
            'album_name' => $album->name,
        ]);

        // Batch update genre without providing album artist
        $data = SongUpdateData::make(genre: 'Metal');
        $result = $this->service->updateSongs([$song1->id, $song2->id], $data);

        foreach ($result->updatedSongs as $updatedSong) {
            self::assertSame(Artist::VARIOUS_NAME, $updatedSong->album_artist->name);
            self::assertTrue($updatedSong->album->is($album));
            self::assertSame('Metal', $updatedSong->genre);
        }
    }

    #[Test]
    public function updateCompilationSongWithExplicitAlbumArtistOverrides(): void
    {
        $user = create_user();
        $this->actingAs($user);

        $variousArtist = Artist::getOrCreate($user, Artist::VARIOUS_NAME);
        $songArtist = Artist::getOrCreate($user, 'Dark Tranquillity');
        $album = Album::getOrCreate($variousArtist, 'A Tribute To The Four Horsemen');

        $song = Song::factory()->for($user, 'owner')->createOne([
            'artist_id' => $songArtist->id,
            'artist_name' => $songArtist->name,
            'album_id' => $album->id,
            'album_name' => $album->name,
        ]);

        // Explicitly change the album artist — should override
        $data = SongUpdateData::make(albumArtistName: 'Dark Tranquillity');
        $result = $this->service->updateSongs([$song->id], $data);

        /** @var Song $updatedSong */
        $updatedSong = $result->updatedSongs->first();

        self::assertSame('Dark Tranquillity', $updatedSong->album_artist->name);
        self::assertFalse($updatedSong->album->is($album));
    }

    #[Test]
    public function rescanIgnoringArtistKeepsTheCurrentArtist(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        $editedArtist = Artist::getOrCreate($owner, 'Edited Artist');
        $song->update(['artist_id' => $editedArtist->id, 'artist_name' => $editedArtist->name]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['artist'],
            force: true,
        ));

        self::assertTrue($song->refresh()->artist->is($editedArtist));
    }

    #[Test]
    public function rescanIgnoringGenreKeepsTheCurrentGenre(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));
        $song->syncGenres('Edited Genre');

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['genre'],
            force: true,
        ));

        self::assertSame('Edited Genre', $song->refresh()->genre);
    }

    #[Test]
    public function rescanByAnotherUserKeepsTheSongsOwnLibraryAndVisibility(): void
    {
        $uploader = create_user();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $uploader,
            makePublic: false,
        ));

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: create_admin(),
            makePublic: true,
            force: true,
        ));

        $song->refresh();

        self::assertTrue($song->artist->user->is($uploader));
        self::assertTrue($song->album->user->is($uploader));
        self::assertFalse($song->is_public);
    }

    #[Test]
    public function rescanIgnoringAlbumKeepsTheCurrentAlbum(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        $editedAlbum = Album::getOrCreate($song->album->artist, 'Edited Album');
        $song->update(['album_id' => $editedAlbum->id, 'album_name' => $editedAlbum->name]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['album'],
            force: true,
        ));

        self::assertTrue($song->refresh()->album->is($editedAlbum));
    }

    #[Test]
    public function rescanIgnoringAlbumArtistKeepsTheCurrentAlbumArtist(): void
    {
        $owner = create_admin();
        $info = app(FileScanner::class)->scan(test_path('songs/full.mp3'));
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        $variousArtists = Artist::getOrCreate($owner, Artist::VARIOUS_NAME);
        $compilation = Album::getOrCreate($variousArtists, $song->album->name);
        $song->update(['album_id' => $compilation->id]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['albumartist'],
            force: true,
        ));

        self::assertTrue($song->refresh()->album->is($compilation));
    }

    #[Test]
    public function rescanIgnoringArtistLeavesTheFilesArtistMbidOut(): void
    {
        $owner = create_admin();
        $path = test_path('songs/full.mp3');
        $info = ScanInformation::make(
            title: 'Song',
            albumName: 'Album',
            artistName: 'Original Artist',
            artistMbid: 'original-artist-mbid',
            track: 1,
            disc: 1,
            genre: '',
            lyrics: '',
            length: 10,
            path: $path,
            hash: 'hash',
            mTime: get_mtime($path),
            mimeType: 'audio/mpeg',
            fileSize: 1_024,
        );
        $song = $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(owner: $owner));

        $editedArtist = Artist::getOrCreate($owner, 'Edited Artist');
        $song->update(['artist_id' => $editedArtist->id, 'artist_name' => $editedArtist->name]);

        $this->service->createOrUpdateSongFromScan($info, ScanConfiguration::make(
            owner: $owner,
            ignores: ['artist'],
            force: true,
        ));

        self::assertNull($editedArtist->refresh()->mbid);
    }

    #[Test]
    public function fillMissingFileSizeOfExistingFile(): void
    {
        $song = Song::factory()->createOne(['file_size' => null, 'path' => test_path('songs/full.mp3')]);

        self::assertTrue($this->service->fillMissingFileSize($song));
        self::assertSame(File::size(test_path('songs/full.mp3')), $song->refresh()->file_size);
    }

    #[Test]
    public function leaveFileSizeEmptyWhenTheFileIsMissing(): void
    {
        $song = Song::factory()->createOne(['file_size' => null, 'path' => test_path('songs/missing.mp3')]);

        self::assertFalse($this->service->fillMissingFileSize($song));
        self::assertNull($song->refresh()->file_size);
    }
}
