<?php

namespace App\Http\Controllers;

use App\Services\PwaManifestService;
use Illuminate\Http\JsonResponse;

class RemoteManifestController extends Controller
{
    public function __invoke(PwaManifestService $manifestService): JsonResponse
    {
        return response()
            ->json($manifestService->getRemoteManifest())
            ->header('Content-Type', 'application/manifest+json');
    }
}
