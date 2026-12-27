<?php

namespace App\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use Carbon\CarbonInterface;
use Closure;
use Illuminate\Cache\RateLimiter;
use Illuminate\Container\Attributes\Singleton;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Sleep;

/**
 * Keeps this installation within Ticketmaster's default quota of 5 calls per second and 5,000 calls per day.
 */
#[Singleton]
class TicketmasterRateLimiter
{
    private const string PAUSED_KEY = 'ticketmaster calls paused';
    private const string PER_SECOND_KEY = 'ticketmaster calls per second';
    private const string PER_DAY_KEY = 'ticketmaster calls per day';
    private const int MAX_CALLS_PER_SECOND = 4;
    private const int MAX_CALLS_PER_DAY = 4_000;
    private const int SECONDS_PER_DAY = 86_400;
    private const int SLOT_RETRY_MILLISECONDS = 250;

    private bool $waitsForSlots = false;

    public function __construct(
        private readonly RateLimiter $limiter,
    ) {}

    /**
     * Lets the calls made inside the callback wait for the next per-second slot instead of failing.
     *
     * @template TResult
     *
     * @param Closure(): TResult $callback
     *
     * @return TResult
     */
    public function waitForCallSlots(Closure $callback): mixed
    {
        $previouslyWaited = $this->waitsForSlots;
        $this->waitsForSlots = true;

        try {
            return $callback();
        } finally {
            $this->waitsForSlots = $previouslyWaited;
        }
    }

    /**
     * Whether calls are paused or today's quota is used up, so no wait would get a slot.
     */
    public function refusesCalls(): bool
    {
        return (
            Cache::has(self::PAUSED_KEY) || $this->limiter->tooManyAttempts(self::PER_DAY_KEY, self::MAX_CALLS_PER_DAY)
        );
    }

    public function takeCallSlot(): void
    {
        while (true) {
            throw_if($this->refusesCalls(), TicketmasterBusyException::create());

            if (!$this->limiter->tooManyAttempts(self::PER_SECOND_KEY, self::MAX_CALLS_PER_SECOND)) {
                break;
            }

            throw_unless($this->waitsForSlots, TicketmasterBusyException::create());

            Sleep::for(self::SLOT_RETRY_MILLISECONDS)->milliseconds();
        }

        $this->limiter->hit(self::PER_SECOND_KEY, 1);
        $this->limiter->hit(self::PER_DAY_KEY, self::SECONDS_PER_DAY);
    }

    public function pauseUntil(CarbonInterface $until): void
    {
        Cache::put(self::PAUSED_KEY, true, $until);
    }
}
