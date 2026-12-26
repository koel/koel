<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\SetLastfmSessionKeyRequest;
use App\Models\User;
use App\Services\Integrations\LastfmService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Response;

class SetLastfmSessionKeyController extends Controller
{
    /** @param User $user */
    public function __invoke(
        SetLastfmSessionKeyRequest $request,
        LastfmService $lastfm,
        Authenticatable $user,
    ): Response {
        $lastfm->setUserSessionKey($user, $request->key);

        return response()->noContent();
    }
}
