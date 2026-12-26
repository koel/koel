<?php

namespace App\Http\Controllers;

use App\Attributes\DisabledInDemo;
use App\Facades\License;
use App\Services\Auth\AuthenticationService;
use App\Services\Auth\ProxyAuthService;
use Illuminate\Http\Request;
use Illuminate\View\View;

#[DisabledInDemo]
class IndexController extends Controller
{
    public function __invoke(Request $request, ProxyAuthService $proxyAuthService, AuthenticationService $auth): View
    {
        $data = ['token' => null];

        if (License::isPlus() && config('koel.proxy_auth.enabled')) {
            $data['token'] = optional(
                $proxyAuthService->tryGetProxyAuthenticatedUserFromRequest($request),
                static fn ($user): array => $auth->logUserIn($user)->toArray(),
            );
        }

        return view('index', $data);
    }
}
