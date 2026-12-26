<?php

namespace App\Http\Controllers\API;

use App\Attributes\RequiresPlus;
use App\Http\Controllers\Controller;
use App\Http\Resources\ArtistLiveEventResource;
use App\Models\User;
use App\Services\Integrations\TicketmasterService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Response;

#[RequiresPlus]
class FetchNearbyEventsController extends Controller
{
    /** @param User $user */
    public function __construct(
        private readonly Authenticatable $user,
    ) {}

    public function __invoke(TicketmasterService $ticketmasterService, Request $request): AnonymousResourceCollection
    {
        abort_unless(TicketmasterService::used(), Response::HTTP_NOT_FOUND);

        return ArtistLiveEventResource::collection($ticketmasterService->getNearbyEventsForUser(
            $this->user,
            $request->getClientIp(),
        ));
    }
}
