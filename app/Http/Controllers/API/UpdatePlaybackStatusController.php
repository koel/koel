<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use App\Http\Requests\API\UpdatePlaybackStatusRequest;
use App\Models\User;
use App\Repositories\SongRepository;
use App\Services\Podcast\PodcastService;
use App\Services\QueueService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Response;

class UpdatePlaybackStatusController extends Controller
{
    /** @param User $user */
    public function __invoke(
        UpdatePlaybackStatusRequest $request,
        SongRepository $songRepository,
        QueueService $queueService,
        PodcastService $podcastService,
        Authenticatable $user,
    ): Response {
        $song = $songRepository->getOneAccessibleWithoutRelations($request->song, $user);

        $queueService->updatePlaybackStatus($user, $song, $request->position);

        if ($song->isEpisode()) {
            $podcastService->updateEpisodeProgress($user, $song, $request->position);
        }

        return response()->noContent();
    }
}
