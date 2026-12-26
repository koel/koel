<?php

namespace App\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use Carbon\CarbonInterface;
use Illuminate\Cache\RateLimiter;
use Illuminate\Support\Facades\Cache;

/**
 * Keeps this installation within Ticketmaster's default quota of 5 calls per second and 5,000 calls per day.
 */
class TicketmasterRateLimiter
{
    private const string PAUSED_KEY = 'ticketmaster calls paused';
    private const string PER_SECOND_KEY = 'ticketmaster calls per second';
    private const string PER_DAY_KEY = 'ticketmaster calls per day';
    private const int MAX_CALLS_PER_SECOND = 4;
    private const int MAX_CALLS_PER_DAY = 4_000;
    private const int SECONDS_PER_DAY = 86_400;

    public function __construct(
        private readonly RateLimiter $limiter,
    ) {}

    public function takeCallSlot(): void
    {
        throw_if(
            Cache::has(self::PAUSED_KEY)
            || $this->limiter->tooManyAttempts(self::PER_SECOND_KEY, self::MAX_CALLS_PER_SECOND)
            || $this->limiter->tooManyAttempts(self::PER_DAY_KEY, self::MAX_CALLS_PER_DAY),
            TicketmasterBusyException::create(),
        );

        $this->limiter->hit(self::PER_SECOND_KEY, 1);
        $this->limiter->hit(self::PER_DAY_KEY, self::SECONDS_PER_DAY);
    }

    public function pauseUntil(CarbonInterface $until): void
    {
        Cache::put(self::PAUSED_KEY, true, $until);
    }
}
