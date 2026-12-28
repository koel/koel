<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\AlbumResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\Pagination\PaginationStrategyResolver;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;

class PaginateAlbumsByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(Request $request, Tag $tag, AlbumRepository $repository, Authenticatable $user)
    {
        $this->authorize('own', $tag);

        return AlbumResource::collection($repository->paginateByTag(
            tag: $tag,
            strategy: PaginationStrategyResolver::resolve($request),
            user: $user,
        ));
    }
}
