<?php

namespace App\Http\Controllers\API\PlaylistCollaboration;

use App\Attributes\RequiresPlus;
use App\Http\Controllers\Controller;
use App\Http\Resources\PlaylistCollaborationTokenResource;
use App\Models\Playlist;
use App\Services\Playlist\PlaylistCollaborationService;
use Illuminate\Contracts\Auth\Authenticatable;

#[RequiresPlus]
class CreatePlaylistCollaborationTokenController extends Controller
{
    public function __invoke(
        Playlist $playlist,
        PlaylistCollaborationService $collaborationService,
        Authenticatable $user,
    ): PlaylistCollaborationTokenResource {
        $this->authorize('invite-collaborators', $playlist);

        return PlaylistCollaborationTokenResource::make($collaborationService->createToken($playlist));
    }
}
