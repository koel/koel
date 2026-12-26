<?php

namespace App\Services\Integrations;

use App\Enums\ListenBrainzListenType;
use App\Http\Integrations\ListenBrainz\Requests\SubmitListensRequest;
use App\Http\Integrations\ListenBrainz\Requests\ValidateTokenRequest;
use App\Http\Integrations\Sonosphere\SonosphereConnector;
use App\Models\Song;
use App\Models\User;
use App\Services\Contracts\Scrobbler;
use SensitiveParameter;

class SonosphereService implements Scrobbler
{
    public function __construct(
        private readonly SonosphereConnector $connector,
    ) {}

    public function isConnected(User $user): bool
    {
        return (bool) $user->preferences->sonosphereToken;
    }

    public function scrobble(Song $song, User $user, int $timestamp): void
    {
        rescue(fn () => $this->connector->send(
            new SubmitListensRequest(
                $song,
                $user->preferences->sonosphereToken,
                ListenBrainzListenType::SINGLE,
                $timestamp,
            ),
        ));
    }

    public function updateNowPlaying(Song $song, User $user): void
    {
        rescue(fn () => $this->connector->send(
            new SubmitListensRequest($song, $user->preferences->sonosphereToken, ListenBrainzListenType::PLAYING_NOW),
        ));
    }

    /**
     * Determine whether the token is accepted by Sonosphere, so that an invalid one is never stored.
     */
    public function validateToken(#[SensitiveParameter] string $token): bool
    {
        return rescue(
            fn (): bool => (bool) object_get(
                $this->connector->send(new ValidateTokenRequest($token))->object(),
                'valid',
            ),
            false,
        );
    }

    public function setUserToken(User $user, #[SensitiveParameter] ?string $token): void
    {
        $user->preferences->sonosphereToken = $token;
        $user->save();
    }
}
