<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Models\User;
use App\Services\Integrations\LastfmService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Response;

class DisconnectFromLastfmController extends Controller
{
    /** @param User $user */
    public function __invoke(LastfmService $lastfm, Authenticatable $user): Response
    {
        $lastfm->setUserSessionKey($user, null);

        return response()->noContent();
    }
}
