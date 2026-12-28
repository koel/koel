<?php

namespace Tests\Integration\Services\Integrations;

use App\Http\Integrations\ListenBrainz\Requests\SubmitListensRequest;
use App\Http\Integrations\ListenBrainz\Requests\ValidateTokenRequest;
use App\Models\Song;
use App\Services\Integrations\SonosphereService;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Http\Response;
use Saloon\Laravel\Saloon;
use Tests\TestCase;

use function Tests\create_user;

class SonosphereServiceTest extends TestCase
{
    private SonosphereService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(SonosphereService::class);
    }

    #[Test]
    public function scrobble(): void
    {
        $user = create_user(['preferences' => ['sonosphere_token' => 'my_token']]);
        $song = Song::factory()->createOne();

        Saloon::fake([SubmitListensRequest::class => MockResponse::make()]);

        $this->service->scrobble($song, $user, 100);

        Saloon::assertSent(static function (SubmitListensRequest $request, Response $response): bool {
            self::assertSame('Token my_token', $request->headers()->get('Authorization'));
            self::assertSame('https://sonosphere.fm/1/submit-listens', $response->getPendingRequest()->getUrl());
            self::assertSame('single', $request->body()->all()['listen_type']);

            return true;
        });
    }

    #[Test]
    public function updateNowPlaying(): void
    {
        $user = create_user(['preferences' => ['sonosphere_token' => 'my_token']]);
        $song = Song::factory()->createOne();

        Saloon::fake([SubmitListensRequest::class => MockResponse::make()]);

        $this->service->updateNowPlaying($song, $user);

        Saloon::assertSent(static function (SubmitListensRequest $request, Response $response): bool {
            self::assertSame('https://sonosphere.fm/1/submit-listens', $response->getPendingRequest()->getUrl());
            self::assertSame('playing_now', $request->body()->all()['listen_type']);

            return true;
        });
    }

    #[Test]
    public function validateToken(): void
    {
        Saloon::fake([ValidateTokenRequest::class => MockResponse::make(['valid' => true])]);

        self::assertTrue($this->service->validateToken('good_token'));

        Saloon::assertSent(static function (ValidateTokenRequest $request, Response $response): bool {
            self::assertSame('Token good_token', $request->headers()->get('Authorization'));
            self::assertSame('https://sonosphere.fm/1/validate-token', $response->getPendingRequest()->getUrl());

            return true;
        });
    }

    #[Test]
    public function invalidTokenIsRejected(): void
    {
        Saloon::fake([ValidateTokenRequest::class => MockResponse::make(['valid' => false], 200)]);

        self::assertFalse($this->service->validateToken('bad_token'));
    }

    #[Test]
    public function isConnected(): void
    {
        self::assertTrue($this->service->isConnected(create_user(['preferences' => [
            'sonosphere_token' => 'my_token',
        ]])));

        self::assertFalse($this->service->isConnected(create_user()));
    }

    #[Test]
    public function setUserToken(): void
    {
        $user = create_user();

        $this->service->setUserToken($user, 'my_token');
        self::assertSame('my_token', $user->refresh()->preferences->sonosphereToken);

        $this->service->setUserToken($user, null);
        self::assertNull($user->refresh()->preferences->sonosphereToken);
    }
}
