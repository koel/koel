<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\PodcastResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\Pagination\PaginationStrategyResolver;
use App\Repositories\PodcastRepository;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class PaginatePodcastsByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(Request $request, Tag $tag, PodcastRepository $repository, Authenticatable $user)
    {
        $this->authorize('own', $tag);

        return new AnonymousResourceCollection(
            $repository->paginateByTag(tag: $tag, strategy: PaginationStrategyResolver::resolve($request), user: $user),
            PodcastResource::class,
        );
    }
}
