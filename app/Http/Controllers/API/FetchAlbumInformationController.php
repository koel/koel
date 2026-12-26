<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Models\Album;
use App\Services\Integrations\EncyclopediaService;
use Illuminate\Http\JsonResponse;

class FetchAlbumInformationController extends Controller
{
    public function __invoke(Album $album, EncyclopediaService $encyclopediaService): JsonResponse
    {
        $this->authorize('access', $album);

        return response()->json($encyclopediaService->getAlbumInformation($album));
    }
}
