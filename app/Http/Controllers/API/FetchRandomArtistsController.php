<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\ArtistResource;
use App\Repositories\ArtistRepository;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class FetchRandomArtistsController extends Controller
{
    public function __invoke(ArtistRepository $artistRepository): AnonymousResourceCollection
    {
        return ArtistResource::collection($artistRepository->getRandom(15));
    }
}
