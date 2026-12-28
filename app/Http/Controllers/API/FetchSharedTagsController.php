<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\Tag\FetchSharedTagsRequest;
use App\Http\Resources\TagResource;
use App\Models\User;
use App\Repositories\TagRepository;
use Illuminate\Contracts\Auth\Authenticatable;

class FetchSharedTagsController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly TagRepository $repository,
        private readonly Authenticatable $user,
    ) {}

    public function __invoke(FetchSharedTagsRequest $request)
    {
        return TagResource::collection($this->repository->getSharedByTaggables(
            $this->user,
            $request->taggableType(),
            $request->ids,
        ));
    }
}
