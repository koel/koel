<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\Tag\UpdateTaggableTagsRequest;
use App\Http\Resources\TagResource;
use App\Models\User;
use App\Repositories\TaggableRepository;
use App\Repositories\TagRepository;
use App\Services\TagService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Database\Eloquent\Model;

class UpdateTaggableTagsController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly TaggableRepository $taggableRepository,
        private readonly TagRepository $tagRepository,
        private readonly TagService $tagService,
        private readonly Authenticatable $user,
    ) {}

    public function __invoke(UpdateTaggableTagsRequest $request)
    {
        $type = $request->taggableType();
        $taggables = $this->taggableRepository->getMany($type, $request->ids);

        $taggables->each(fn (Model $taggable) => $this->authorize('access', $taggable));

        $this->tagService->updateTaggableTags(
            $this->user,
            $type,
            $taggables->modelKeys(),
            $request->addedNames(),
            $request->removedNames(),
        );

        return TagResource::collection($this->tagRepository->getAllOwnedBy($this->user));
    }
}
