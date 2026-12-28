<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\ArtistResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\ArtistRepository;
use App\Repositories\Pagination\PaginationStrategyResolver;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;

class PaginateArtistsByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(Request $request, Tag $tag, ArtistRepository $repository, Authenticatable $user)
    {
        $this->authorize('own', $tag);

        return ArtistResource::collection($repository->paginateByTag(
            tag: $tag,
            strategy: PaginationStrategyResolver::resolve($request),
            user: $user,
        ));
    }
}
