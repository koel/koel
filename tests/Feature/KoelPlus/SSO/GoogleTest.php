<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus\SSO;

use Illuminate\Support\Str;
use Laravel\Socialite\Facades\Socialite;
use Laravel\Socialite\Two\User as GoogleUser;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_user;

class GoogleTest extends PlusTestCase
{
    #[Test]
    public function callbackWithNewUser(): void
    {
        $googleUser = Mockery::mock(GoogleUser::class, [
            'getEmail' => 'bruce@iron.com',
            'getName' => 'Bruce Dickinson',
            'getAvatar' => 'https://lh3.googleusercontent.com/a/vatar',
            'getId' => Str::random(),
        ]);

        Socialite::expects('driver->user')->andReturn($googleUser);

        $response = $this->get('auth/google/callback');
        $response->assertOk();
        $response->assertViewIs('sso-callback');
        $response->assertViewHas(
            'loginResponse',
            static fn (array $loginResponse): bool => isset($loginResponse['token']),
        );
    }

    #[Test]
    public function callbackWithExistingEmail(): void
    {
        create_user(['email' => 'bruce@iron.com']);

        $googleUser = Mockery::mock(GoogleUser::class, [
            'getEmail' => 'bruce@iron.com',
            'getName' => 'Bruce Dickinson',
            'getAvatar' => 'https://lh3.googleusercontent.com/a/vatar',
            'getId' => Str::random(),
        ]);

        Socialite::expects('driver->user')->andReturn($googleUser);

        $response = $this->get('auth/google/callback');
        $response->assertOk();
        $response->assertViewIs('sso-callback');
        $response->assertViewHas(
            'loginResponse',
            static fn (array $loginResponse): bool => isset($loginResponse['token']),
        );
    }

    #[Test]
    public function callbackWithExistingSSOUser(): void
    {
        create_user([
            'sso_provider' => 'Google',
            'sso_id' => '123',
            'email' => 'bruce@iron.com',
        ]);

        $googleUser = Mockery::mock(GoogleUser::class, [
            'getEmail' => 'bruce@iron.com',
            'getName' => 'Bruce Dickinson',
            'getAvatar' => 'https://lh3.googleusercontent.com/a/vatar',
            'getId' => '123',
        ]);

        Socialite::expects('driver->user')->andReturn($googleUser);

        $response = $this->get('auth/google/callback');
        $response->assertOk();
        $response->assertViewIs('sso-callback');
        $response->assertViewHas(
            'loginResponse',
            static fn (array $loginResponse): bool => isset($loginResponse['token']),
        );
    }

    #[Test]
    public function callbackAsksForTheTwoFactorCode(): void
    {
        create_user([
            'sso_provider' => 'Google',
            'sso_id' => '123',
            'email' => 'bruce@iron.com',
            'two_factor_confirmed_at' => now(),
        ]);

        $googleUser = Mockery::mock(GoogleUser::class, [
            'getEmail' => 'bruce@iron.com',
            'getName' => 'Bruce Dickinson',
            'getAvatar' => 'https://lh3.googleusercontent.com/a/vatar',
            'getId' => '123',
        ]);

        Socialite::expects('driver->user')->andReturn($googleUser);

        $response = $this->get('auth/google/callback');
        $response->assertOk();
        $response->assertViewIs('sso-callback');
        $response->assertViewHas(
            'loginResponse',
            static fn (array $loginResponse): bool => (
                $loginResponse['two_factor'] === true
                && isset($loginResponse['login_token'])
                && !isset($loginResponse['token'])
            ),
        );
    }
}
