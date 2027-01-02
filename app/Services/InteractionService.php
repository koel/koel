<?php

namespace App\Services;

use App\Models\Interaction;
use App\Models\Play;
use App\Models\Song as Playable;
use App\Models\User;
use Carbon\CarbonInterface;
use Illuminate\Support\Facades\DB;

class InteractionService
{
    public function __construct(
        private readonly ListeningStatisticsService $listeningStatisticsService,
    ) {}

    public function increasePlayCount(Playable $playable, User $user, ?CarbonInterface $playedAt = null): Interaction
    {
        $playedAt ??= now();

        if (!$playable->isEpisode()) {
            Play::query()->create([
                'user_id' => $user->id,
                'song_id' => $playable->id,
                'played_at' => $playedAt,
            ]);

            $this->listeningStatisticsService->markPlaysChanged($user);
        }

        return DB::transaction(static fn (): Interaction => tap(
            Interaction::query()
                ->lockForUpdate()
                ->firstOrCreate([
                    'song_id' => $playable->id,
                    'user_id' => $user->id,
                ]),
            static function (Interaction $interaction) use ($playedAt): void {
                $interaction->last_played_at = max($interaction->last_played_at, $playedAt->toDateTimeString());

                ++$interaction->play_count;
                $interaction->save();
            },
        ));
    }
}
