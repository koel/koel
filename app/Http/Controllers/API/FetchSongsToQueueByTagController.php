<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\Tag\FetchSongsToQueueByTagRequest;
use App\Http\Resources\SongResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\SongRepository;
use Illuminate\Contracts\Auth\Authenticatable;

class FetchSongsToQueueByTagController extends Controller
{
    /** @param User $user */
    public function __invoke(
        FetchSongsToQueueByTagRequest $request,
        Tag $tag,
        SongRepository $repository,
        Authenticatable $user,
    ) {
        $this->authorize('own', $tag);

        return SongResource::collection($repository->getByTag(
            $tag,
            (int) $request->limit,
            $request->boolean('random'),
            $user,
        ));
    }
}
