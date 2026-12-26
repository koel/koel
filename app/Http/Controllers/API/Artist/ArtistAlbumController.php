<?php

namespace App\Http\Controllers\API\Artist;

use App\Http\Controllers\Controller;
use App\Http\Resources\AlbumResource;
use App\Models\Artist;
use App\Repositories\AlbumRepository;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class ArtistAlbumController extends Controller
{
    public function __construct(
        private readonly AlbumRepository $albumRepository,
    ) {}

    public function index(Artist $artist): AnonymousResourceCollection
    {
        return AlbumResource::collection($this->albumRepository->getByArtist($artist));
    }
}
