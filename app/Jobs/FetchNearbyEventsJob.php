<?php

namespace App\Jobs;

use App\Models\User;
use App\Services\Integrations\NearbyEventService;
use Illuminate\Contracts\Queue\ShouldBeUnique;

class FetchNearbyEventsJob extends QueuedJob implements ShouldBeUnique
{
    public int $uniqueFor = 600;

    public function __construct(
        private readonly User $user,
        private readonly string $countryCode,
    ) {}

    public function uniqueId(): string
    {
        return "{$this->user->id}:{$this->countryCode}";
    }

    public function handle(NearbyEventService $nearbyEventService): void
    {
        $nearbyEventService->fetchNearbyEventsForUser($this->user, $this->countryCode);
    }
}
