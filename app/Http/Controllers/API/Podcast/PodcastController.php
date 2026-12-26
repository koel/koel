<?php

namespace App\Http\Controllers\API\Podcast;

use App\Attributes\DisabledInDemo;
use App\Exceptions\ApplePodcastsFeedNotFoundException;
use App\Exceptions\UserAlreadySubscribedToPodcastException;
use App\Http\Controllers\Controller;
use App\Http\Requests\API\Podcast\PodcastStoreRequest;
use App\Http\Resources\PodcastResource;
use App\Http\Resources\PodcastResourceCollection;
use App\Models\Podcast;
use App\Models\User;
use App\Repositories\PodcastRepository;
use App\Services\Podcast\PodcastService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;
use Illuminate\Http\Response;
use Illuminate\Validation\ValidationException;

class PodcastController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly PodcastService $podcastService,
        private readonly PodcastRepository $podcastRepository,
        private readonly Authenticatable $user,
    ) {}

    public function index(Request $request): PodcastResourceCollection
    {
        return PodcastResource::collection($this->podcastRepository->getAllSubscribedByUser(
            $request->boolean('favorites_only'),
            $this->user,
        ));
    }

    #[DisabledInDemo]
    public function store(PodcastStoreRequest $request): PodcastResource
    {
        $this->authorize('create', Podcast::class);

        try {
            return PodcastResource::make($this->podcastService->addPodcast($request->url, $this->user));
        } catch (UserAlreadySubscribedToPodcastException) {
            abort(Response::HTTP_CONFLICT, 'You have already subscribed to this podcast.');
        } catch (ApplePodcastsFeedNotFoundException) {
            throw ValidationException::withMessages(['url' => "Couldn't find this podcast's feed on Apple Podcasts."]);
        }
    }

    public function show(Podcast $podcast): PodcastResource
    {
        $this->authorize('view', $podcast);

        return PodcastResource::make($podcast);
    }
}
