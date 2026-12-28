<?php

declare(strict_types=1);

namespace Tests\Unit\Services;

use App\Models\Song;
use App\Models\User;
use App\Services\Integrations\LastfmService;
use App\Services\Integrations\ListenBrainzService;
use App\Services\Integrations\SonosphereService;
use App\Services\ScrobbleService;
use Mockery;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class ScrobbleServiceTest extends TestCase
{
    private LastfmService|MockInterface $lastfm;
    private ListenBrainzService|MockInterface $listenBrainz;
    private SonosphereService|MockInterface $sonosphere;
    private ScrobbleService $service;
    private User $user;

    public function setUp(): void
    {
        parent::setUp();

        $this->lastfm = Mockery::mock(LastfmService::class);
        $this->listenBrainz = Mockery::mock(ListenBrainzService::class);
        $this->sonosphere = Mockery::mock(SonosphereService::class);
        $this->service = new ScrobbleService($this->lastfm, $this->listenBrainz, $this->sonosphere);
        $this->user = create_user();
    }

    #[Test]
    public function scrobblesToEveryConnectedService(): void
    {
        $song = Song::factory()->make();
        $this->lastfm->allows('isConnected')->andReturnTrue();
        $this->listenBrainz->allows('isConnected')->andReturnTrue();
        $this->sonosphere->allows('isConnected')->andReturnTrue();

        $this->lastfm->expects('scrobble')->with($song, $this->user, 100);
        $this->listenBrainz->expects('scrobble')->with($song, $this->user, 100);
        $this->sonosphere->expects('scrobble')->with($song, $this->user, 100);

        $this->service->scrobble($song, $this->user, 100);
    }

    #[Test]
    public function skipsDisconnectedServices(): void
    {
        $song = Song::factory()->make();
        $this->lastfm->allows('isConnected')->andReturnFalse();
        $this->listenBrainz->allows('isConnected')->andReturnTrue();
        $this->sonosphere->allows('isConnected')->andReturnFalse();

        $this->lastfm->shouldNotReceive('scrobble');
        $this->listenBrainz->expects('scrobble')->with($song, $this->user, 100);
        $this->sonosphere->shouldNotReceive('scrobble');

        $this->service->scrobble($song, $this->user, 100);
    }

    #[Test]
    public function updatesNowPlayingOnConnectedServicesOnly(): void
    {
        $song = Song::factory()->make();
        $this->lastfm->allows('isConnected')->andReturnFalse();
        $this->listenBrainz->allows('isConnected')->andReturnTrue();
        $this->sonosphere->allows('isConnected')->andReturnFalse();

        $this->lastfm->shouldNotReceive('updateNowPlaying');
        $this->listenBrainz->expects('updateNowPlaying')->with($song, $this->user);
        $this->sonosphere->shouldNotReceive('updateNowPlaying');

        $this->service->updateNowPlaying($song, $this->user);
    }

    #[Test]
    public function hasConnectedScrobbler(): void
    {
        $this->lastfm->allows('isConnected')->andReturnFalse();
        $this->listenBrainz->allows('isConnected')->andReturnTrue();
        $this->sonosphere->allows('isConnected')->andReturnFalse();

        self::assertTrue($this->service->hasConnectedScrobbler($this->user));
    }

    #[Test]
    public function hasNoConnectedScrobbler(): void
    {
        $this->lastfm->allows('isConnected')->andReturnFalse();
        $this->listenBrainz->allows('isConnected')->andReturnFalse();
        $this->sonosphere->allows('isConnected')->andReturnFalse();

        self::assertFalse($this->service->hasConnectedScrobbler($this->user));
    }
}
