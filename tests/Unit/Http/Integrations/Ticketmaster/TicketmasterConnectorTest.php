<?php

declare(strict_types=1);

namespace Tests\Unit\Http\Integrations\Ticketmaster;

use App\Exceptions\TicketmasterBusyException;
use App\Http\Integrations\Ticketmaster\Requests\AttractionSearchRequest;
use App\Http\Integrations\Ticketmaster\TicketmasterConnector;
use App\Services\Integrations\TicketmasterRateLimiter;
use Carbon\CarbonInterface;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use Saloon\Exceptions\Request\RequestException;
use Saloon\Http\Faking\MockResponse;
use Saloon\Laravel\Facades\Saloon;
use Tests\TestCase;

class TicketmasterConnectorTest extends TestCase
{
    #[Test]
    public function takeASlotBeforeEveryCall(): void
    {
        Saloon::fake([AttractionSearchRequest::class => MockResponse::make(body: [])]);
        $rateLimiter = Mockery::mock(TicketmasterRateLimiter::class);
        $rateLimiter->expects('takeCallSlot');

        (new TicketmasterConnector($rateLimiter))->send(new AttractionSearchRequest('Slayer'));
    }

    #[Test]
    public function sendNothingWhenNoSlotIsFree(): void
    {
        Saloon::fake([AttractionSearchRequest::class => MockResponse::make(body: [])]);
        $rateLimiter = Mockery::mock(TicketmasterRateLimiter::class);
        $rateLimiter->expects('takeCallSlot')->andThrow(TicketmasterBusyException::create());

        try {
            (new TicketmasterConnector($rateLimiter))->send(new AttractionSearchRequest('Slayer'));
            self::fail('The call went out without a slot.');
        } catch (TicketmasterBusyException) {
            Saloon::assertNothingSent();
        }
    }

    #[Test]
    public function pauseUntilTheResetTimeWhenTicketmasterRefusesTheCall(): void
    {
        Saloon::fake([
            AttractionSearchRequest::class => MockResponse::make(status: 429, headers: [
                'Rate-Limit-Reset' => '1798761600000',
            ]),
        ]);
        $rateLimiter = Mockery::mock(TicketmasterRateLimiter::class);
        $rateLimiter->allows('takeCallSlot');
        $rateLimiter
            ->expects('pauseUntil')
            ->with(Mockery::on(static fn (CarbonInterface $until): bool => $until->getTimestamp() === 1_798_761_600));

        $this->expectException(RequestException::class);

        (new TicketmasterConnector($rateLimiter))->send(new AttractionSearchRequest('Slayer'));
    }
}
