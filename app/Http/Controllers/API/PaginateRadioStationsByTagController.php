<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Resources\RadioStationResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\Pagination\PaginationStrategyResolver;
use App\Repositories\RadioStationRepository;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;

class PaginateRadioStationsByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(Request $request, Tag $tag, RadioStationRepository $repository, Authenticatable $user)
    {
        $this->authorize('own', $tag);

        return RadioStationResource::collection($repository->paginateByTag(
            tag: $tag,
            strategy: PaginationStrategyResolver::resolve($request),
            user: $user,
        ));
    }
}
