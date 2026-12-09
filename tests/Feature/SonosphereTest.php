<?php

namespace Tests\Feature;

use App\Http\Integrations\ListenBrainz\Requests\ValidateTokenRequest;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Http\Faking\MockResponse;
use Saloon\Laravel\Saloon;
use Tests\TestCase;

use function Tests\create_user;

class SonosphereTest extends TestCase
{
    #[Test]
    public function setToken(): void
    {
        Saloon::fake([ValidateTokenRequest::class => MockResponse::make(['valid' => true])]);
        $user = create_user();

        $this->postAs('api/sonosphere/token', ['token' => 'my_token'], $user)->assertNoContent();

        self::assertSame('my_token', $user->refresh()->preferences->sonosphereToken);
    }

    #[Test]
    public function tokenRejectedBySonosphereIsNotStored(): void
    {
        Saloon::fake([ValidateTokenRequest::class => MockResponse::make(['valid' => false])]);
        $user = create_user();

        $this
            ->postAs('api/sonosphere/token', ['token' => 'bad_token'], $user)
            ->assertUnprocessable()
            ->assertJsonValidationErrorFor('token');

        self::assertNull($user->refresh()->preferences->sonosphereToken);
    }

    #[Test]
    public function tokenIsRequired(): void
    {
        $this
            ->postAs('api/sonosphere/token', [], create_user())
            ->assertUnprocessable()
            ->assertJsonValidationErrorFor('token');
    }

    #[Test]
    public function nonStringTokenIsRejectedWithoutCallingSonosphere(): void
    {
        Saloon::fake([ValidateTokenRequest::class => MockResponse::make(['valid' => true])]);

        $this
            ->postAs('api/sonosphere/token', ['token' => ['not', 'a', 'string']], create_user())
            ->assertUnprocessable()
            ->assertJsonValidationErrorFor('token');

        Saloon::assertNothingSent();
    }

    #[Test]
    public function disconnect(): void
    {
        $user = create_user(['preferences' => ['sonosphere_token' => 'my_token']]);

        $this->deleteAs('api/sonosphere/token', [], $user)->assertNoContent();

        self::assertNull($user->refresh()->preferences->sonosphereToken);
    }

    #[Test]
    public function unauthenticatedRequestsAreRejected(): void
    {
        $this->postJson('api/sonosphere/token', ['token' => 'my_token'])->assertUnauthorized();
        $this->deleteJson('api/sonosphere/token')->assertUnauthorized();
    }
}
