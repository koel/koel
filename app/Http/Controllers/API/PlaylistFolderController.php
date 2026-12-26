<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\PlaylistFolder\PlaylistFolderStoreRequest;
use App\Http\Requests\API\PlaylistFolder\PlaylistFolderUpdateRequest;
use App\Http\Resources\PlaylistFolderResource;
use App\Models\PlaylistFolder;
use App\Models\User;
use App\Services\Playlist\PlaylistFolderService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;

class PlaylistFolderController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly PlaylistFolderService $service,
        private readonly Authenticatable $user,
    ) {}

    public function index(): AnonymousResourceCollection
    {
        return PlaylistFolderResource::collection($this->user->playlistFolders);
    }

    public function store(PlaylistFolderStoreRequest $request)
    {
        return PlaylistFolderResource::make($this->service->createFolder(
            $this->user,
            $request->name,
            $request->validated('parent_id'),
        ));
    }

    public function update(PlaylistFolder $playlistFolder, PlaylistFolderUpdateRequest $request)
    {
        $this->authorize('own', $playlistFolder);

        return PlaylistFolderResource::make($this->service->updateFolder($playlistFolder, $request->validated()));
    }

    public function destroy(PlaylistFolder $playlistFolder)
    {
        $this->authorize('own', $playlistFolder);

        $this->service->deleteFolder($playlistFolder);

        return response()->noContent();
    }
}
