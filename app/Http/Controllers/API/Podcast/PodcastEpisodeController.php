<?php

namespace App\Http\Controllers\API\Podcast;

use App\Http\Controllers\Controller;
use App\Http\Resources\SongResource;
use App\Http\Resources\SongResourceCollection;
use App\Models\Podcast;
use App\Repositories\SongRepository;
use App\Services\Podcast\PodcastService;

class PodcastEpisodeController extends Controller
{
    public function __construct(
        private readonly SongRepository $episodeRepository,
        private readonly PodcastService $podcastService,
    ) {}

    public function index(Podcast $podcast): SongResourceCollection
    {
        $this->authorize('view', $podcast);

        if (request()->boolean('refresh')) {
            $this->podcastService->refreshPodcast($podcast);
        }

        return SongResource::collection($this->episodeRepository->getEpisodesByPodcast($podcast));
    }
}
