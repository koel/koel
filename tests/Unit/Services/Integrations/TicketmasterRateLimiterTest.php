<?php

declare(strict_types=1);

namespace Tests\Unit\Services\Integrations;

use App\Exceptions\TicketmasterBusyException;
use App\Services\Integrations\TicketmasterRateLimiter;
use Illuminate\Support\Sleep;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class TicketmasterRateLimiterTest extends TestCase
{
    private TicketmasterRateLimiter $limiter;

    public function setUp(): void
    {
        parent::setUp();

        $this->freezeTime();
        Sleep::fake(syncWithCarbon: true);
        $this->limiter = app(TicketmasterRateLimiter::class);
    }

    #[Test]
    public function allowFourCallsPerSecond(): void
    {
        $this->takeCallSlots(4);

        $this->expectException(TicketmasterBusyException::class);

        $this->limiter->takeCallSlot();
    }

    #[Test]
    public function allowMoreCallsTheNextSecond(): void
    {
        $this->takeCallSlots(4);
        $this->travel(1)->second();

        $this->limiter->takeCallSlot();

        $this->expectNotToPerformAssertions();
    }

    #[Test]
    public function waitForTheNextSecondWhenAllowedToWait(): void
    {
        $this->takeCallSlots(4);

        $this->limiter->waitForCallSlots($this->limiter->takeCallSlot(...));

        Sleep::assertSleptTimes(4);
    }

    #[Test]
    public function refuseCallsWhilePausedEvenWhenAllowedToWait(): void
    {
        $this->limiter->pauseUntil(now()->addMinute());

        $this->expectException(TicketmasterBusyException::class);

        $this->limiter->waitForCallSlots($this->limiter->takeCallSlot(...));
    }

    #[Test]
    public function allowFourThousandCallsPerDay(): void
    {
        for ($i = 0; $i < 1_000; $i++) {
            $this->takeCallSlots(4);
            $this->travel(1)->second();
        }

        $this->expectException(TicketmasterBusyException::class);

        $this->limiter->takeCallSlot();
    }

    #[Test]
    public function refuseCallsWhilePaused(): void
    {
        $this->limiter->pauseUntil(now()->addMinute());

        $this->expectException(TicketmasterBusyException::class);

        $this->limiter->takeCallSlot();
    }

    #[Test]
    public function allowCallsAfterThePauseEnds(): void
    {
        $this->limiter->pauseUntil(now()->addMinute());
        $this->travel(61)->seconds();

        $this->limiter->takeCallSlot();

        $this->expectNotToPerformAssertions();
    }

    private function takeCallSlots(int $count): void
    {
        for ($i = 0; $i < $count; $i++) {
            $this->limiter->takeCallSlot();
        }
    }
}
