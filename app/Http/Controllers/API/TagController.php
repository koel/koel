<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\Tag\TagUpdateRequest;
use App\Http\Resources\TagResource;
use App\Models\Tag;
use App\Models\User;
use App\Repositories\SongRepository;
use App\Repositories\TagRepository;
use App\Services\TagService;
use Illuminate\Contracts\Auth\Authenticatable;

class TagController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly TagService $service,
        private readonly TagRepository $repository,
        private readonly Authenticatable $user,
    ) {}

    public function index()
    {
        return TagResource::collection($this->repository->getAllOwnedBy($this->user));
    }

    public function show(Tag $tag, SongRepository $songRepository)
    {
        $this->authorize('own', $tag);

        return TagResource::make($tag)->withSongsSummary($songRepository->getTaggedSongsSummary($tag, $this->user));
    }

    public function update(Tag $tag, TagUpdateRequest $request)
    {
        $this->authorize('own', $tag);

        return TagResource::make($this->service->renameTag($tag, $request->name));
    }

    public function destroy(Tag $tag)
    {
        $this->authorize('own', $tag);

        $this->service->deleteTag($tag);

        return response()->noContent();
    }
}
