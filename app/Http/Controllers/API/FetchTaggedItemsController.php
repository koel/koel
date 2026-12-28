<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\TaggedItemsResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\ArtistRepository;
use App\Repositories\SongRepository;
use App\Values\TaggedItems;
use Illuminate\Contracts\Auth\Authenticatable;

class FetchTaggedItemsController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly SongRepository $songRepository,
        private readonly AlbumRepository $albumRepository,
        private readonly ArtistRepository $artistRepository,
        private readonly Authenticatable $user,
    ) {}

    public function __invoke(Tag $tag)
    {
        $this->authorize('own', $tag);

        return TaggedItemsResource::make(TaggedItems::make(
            songs: $this->songRepository->getByTag($tag, $this->user),
            albums: $this->albumRepository->getByTag($tag, $this->user),
            artists: $this->artistRepository->getByTag($tag, $this->user),
        ));
    }
}
