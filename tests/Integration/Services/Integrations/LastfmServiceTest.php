<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Integrations;

use App\Http\Integrations\Lastfm\Requests\GetAlbumInfoRequest;
use App\Http\Integrations\Lastfm\Requests\GetArtistInfoRequest;
use App\Http\Integrations\Lastfm\Requests\ScrobbleRequest;
use App\Http\Integrations\Lastfm\Requests\ToggleLoveTrackRequest;
use App\Http\Integrations\Lastfm\Requests\UpdateNowPlayingRequest;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Song;
use App\Services\Integrations\LastfmService;
use App\Values\Album\AlbumInformation;
use App\Values\Artist\ArtistInformation;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\File;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Laravel\Saloon;
use Tests\TestCase;

use function Tests\create_user;
use function Tests\test_path;

class LastfmServiceTest extends TestCase
{
    private LastfmService $service;

    public function setUp(): void
    {
        parent::setUp();

        config([
            'koel.services.lastfm.key' => 'key',
            'koel.services.lastfm.secret' => 'secret',
        ]);

        $this->service = app(LastfmService::class);
    }

    #[Test]
    public function keepArtistInformationWhenTheDefaultCacheIsCleared(): void
    {
        $artist = Artist::factory()->make(['name' => 'Kamelot']);

        Saloon::fake([
            GetArtistInfoRequest::class => MockResponse::make(body: File::get(test_path(
                'fixtures/lastfm/artist.json',
            ))),
        ]);

        $firstInfo = $this->service->getArtistInformation($artist);
        Cache::clear();

        self::assertEquals($firstInfo, $this->service->getArtistInformation($artist));
        Saloon::assertSentCount(1);
    }

    #[Test]
    public function keepAlbumInformationWhenTheDefaultCacheIsCleared(): void
    {
        $album = Album::factory()->for(Artist::factory()->createOne(['name' => 'Kamelot']))->createOne([
            'name' => 'Epica',
        ]);

        Saloon::fake([
            GetAlbumInfoRequest::class => MockResponse::make(body: File::get(test_path('fixtures/lastfm/album.json'))),
        ]);

        $firstInfo = $this->service->getAlbumInformation($album);
        Cache::clear();

        self::assertEquals($firstInfo, $this->service->getAlbumInformation($album));
        Saloon::assertSentCount(1);
    }

    #[Test]
    public function getArtistInformation(): void
    {
        $artist = Artist::factory()->make(['name' => 'Kamelot']);

        Saloon::fake([
            GetArtistInfoRequest::class => MockResponse::make(body: File::get(test_path(
                'fixtures/lastfm/artist.json',
            ))),
        ]);

        $info = $this->service->getArtistInformation($artist);
        self::assertInstanceOf(ArtistInformation::class, $info);

        Saloon::assertSent(static function (GetArtistInfoRequest $request): bool {
            self::assertSame(
                [
                    'method' => 'artist.getInfo',
                    'artist' => 'Kamelot',
                    'autocorrect' => 1,
                    'format' => 'json',
                ],
                $request->query()->all(),
            );

            return true;
        });

        self::assertEquals(
            [
                'url' => 'https://www.last.fm/music/Kamelot',
                'image' => null,
                'bio' => [
                    'summary' => 'Quisque ut nisi.',
                    'full' => 'Quisque ut nisi. Vestibulum ullamcorper mauris at ligula.',
                ],
            ],
            $info->toArray(),
        );
    }

    #[Test]
    public function getArtistInformationForNonExistentArtist(): void
    {
        $artist = Artist::factory()->make(['name' => 'bar']);

        Saloon::fake([
            GetArtistInfoRequest::class => MockResponse::make(body: File::get(test_path(
                'fixtures/lastfm/artist-notfound.json',
            ))),
        ]);

        self::assertNull($this->service->getArtistInformation($artist));
    }

    #[Test]
    public function getAlbumInformation(): void
    {
        $album = Album::factory()->for(Artist::factory()->createOne(['name' => 'Kamelot']))->createOne([
            'name' => 'Epica',
        ]);

        Saloon::fake([
            GetAlbumInfoRequest::class => MockResponse::make(body: File::get(test_path('fixtures/lastfm/album.json'))),
        ]);

        $info = $this->service->getAlbumInformation($album);
        self::assertInstanceOf(AlbumInformation::class, $info);

        Saloon::assertSent(static function (GetAlbumInfoRequest $request): bool {
            self::assertSame(
                [
                    'method' => 'album.getInfo',
                    'artist' => 'Kamelot',
                    'album' => 'Epica',
                    'autocorrect' => 1,
                    'format' => 'json',
                ],
                $request->query()->all(),
            );

            return true;
        });

        self::assertEquals(
            [
                'url' => 'https://www.last.fm/music/Kamelot/Epica',
                'cover' => null,
                'tracks' => [
                    [
                        'title' => 'Track 1',
                        'url' => 'https://foo/track1',
                        'length' => 100,
                    ],
                    [
                        'title' => 'Track 2',
                        'url' => 'https://foo/track2',
                        'length' => 150,
                    ],
                ],
                'wiki' => [
                    'summary' => 'Quisque ut nisi.',
                    'full' => 'Quisque ut nisi. Vestibulum ullamcorper mauris at ligula.',
                ],
            ],
            $info->toArray(),
        );
    }

    #[Test]
    public function getAlbumInformationWithSingleTrack(): void
    {
        $album = Album::factory()->for(Artist::factory()->createOne(['name' => 'Kamelot']))->createOne([
            'name' => 'Single',
        ]);

        Saloon::fake([
            GetAlbumInfoRequest::class => MockResponse::make(body: File::get(test_path(
                'fixtures/lastfm/album-single-track.json',
            ))),
        ]);

        $info = $this->service->getAlbumInformation($album);
        self::assertInstanceOf(AlbumInformation::class, $info);

        self::assertCount(1, $info->toArray()['tracks']);
        self::assertSame(
            [
                'title' => 'Only Track',
                'length' => 200,
                'url' => 'https://foo/only-track',
            ],
            $info->toArray()['tracks'][0],
        );
    }

    #[Test]
    public function getAlbumInformationForNonExistentAlbum(): void
    {
        $album = Album::factory()->for(Artist::factory()->createOne(['name' => 'Kamelot']))->createOne([
            'name' => 'Foo',
        ]);

        Saloon::fake([
            GetAlbumInfoRequest::class => MockResponse::make(body: File::get(test_path(
                'fixtures/lastfm/album-notfound.json',
            ))),
        ]);

        self::assertNull($this->service->getAlbumInformation($album));
    }

    #[Test]
    public function scrobble(): void
    {
        $user = create_user([
            'preferences' => [
                'lastfm_session_key' => 'my_key',
            ],
        ]);
        $song = Song::factory()->createOne();

        Saloon::fake([ScrobbleRequest::class => MockResponse::make()]);

        $this->service->scrobble($song, $user, 100);

        Saloon::assertSent(static function (ScrobbleRequest $request) use ($song): bool {
            self::assertSame(
                [
                    'method' => 'track.scrobble',
                    'artist' => $song->artist->name,
                    'track' => $song->title,
                    'timestamp' => 100,
                    'sk' => 'my_key',
                    'album' => $song->album->name,
                ],
                $request->body()->all(),
            );

            return true;
        });
    }

    /** @return array<mixed> */
    public static function provideToggleLoveTrackData(): array
    {
        return [
            [true,  'track.love'],
            [false, 'track.unlove'],
        ];
    }

    #[DataProvider('provideToggleLoveTrackData')]
    #[Test]
    public function toggleLoveTrack(bool $love, string $method): void
    {
        $user = create_user([
            'preferences' => [
                'lastfm_session_key' => 'my_key',
            ],
        ]);
        $song = Song::factory()->createOne();

        Saloon::fake([ToggleLoveTrackRequest::class => MockResponse::make()]);

        $this->service->toggleLoveTrack($song, $user, $love);

        Saloon::assertSent(static function (ToggleLoveTrackRequest $request) use ($song, $love): bool {
            self::assertSame(
                [
                    'method' => $love ? 'track.love' : 'track.unlove',
                    'sk' => 'my_key',
                    'artist' => $song->artist->name,
                    'track' => $song->title,
                ],
                $request->body()->all(),
            );

            return true;
        });
    }

    #[Test]
    public function updateNowPlaying(): void
    {
        $user = create_user([
            'preferences' => [
                'lastfm_session_key' => 'my_key',
            ],
        ]);
        $song = Song::factory()->for(Artist::factory()->createOne(['name' => 'foo']))->createOne(['title' => 'bar']);

        Saloon::fake([UpdateNowPlayingRequest::class => MockResponse::make()]);

        $this->service->updateNowPlaying($song, $user);

        Saloon::assertSent(static function (UpdateNowPlayingRequest $request) use ($song): bool {
            self::assertSame(
                [
                    'method' => 'track.updateNowPlaying',
                    'artist' => $song->artist->name,
                    'track' => $song->title,
                    'duration' => $song->length,
                    'sk' => 'my_key',
                    'album' => $song->album->name,
                ],
                $request->body()->all(),
            );

            return true;
        });
    }
}
