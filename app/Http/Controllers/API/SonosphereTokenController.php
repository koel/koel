<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\SetSonosphereTokenRequest;
use App\Models\User;
use App\Services\Integrations\SonosphereService;
use Illuminate\Contracts\Auth\Authenticatable;

class SonosphereTokenController extends Controller
{
    public function __construct(
        private readonly SonosphereService $sonosphere,
    ) {}

    /** @param User $user */
    public function store(SetSonosphereTokenRequest $request, Authenticatable $user)
    {
        $this->sonosphere->setUserToken($user, $request->token);

        return response()->noContent();
    }

    /** @param User $user */
    public function destroy(Authenticatable $user)
    {
        $this->sonosphere->setUserToken($user, null);

        return response()->noContent();
    }
}
