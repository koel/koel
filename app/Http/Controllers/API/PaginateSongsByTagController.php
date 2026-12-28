<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\Tag\PaginateSongsByTagRequest;
use App\Http\Resources\SongResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\Pagination\PaginationStrategyResolver;
use App\Repositories\SongRepository;
use Illuminate\Contracts\Auth\Authenticatable;

class PaginateSongsByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(
        PaginateSongsByTagRequest $request,
        Tag $tag,
        SongRepository $repository,
        Authenticatable $user,
    ) {
        $this->authorize('own', $tag);

        return SongResource::collection($repository->paginateByTag(
            tag: $tag,
            sortColumns: $request->sort ? explode(',', $request->sort) : ['songs.title_sort'],
            sortDirection: $request->order ?: 'asc',
            strategy: PaginationStrategyResolver::resolve($request),
            user: $user,
        ));
    }
}
