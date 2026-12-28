<?php

namespace App\Http\Integrations\Sonosphere;

use App\Http\Integrations\ListenBrainz\ListenBrainzConnector;

/**
 * Sonosphere exposes a ListenBrainz-compatible API, so the ListenBrainz requests work as-is.
 */
class SonosphereConnector extends ListenBrainzConnector
{
    public function resolveBaseUrl(): string
    {
        return config('koel.services.sonosphere.endpoint');
    }
}
