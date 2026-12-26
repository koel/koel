<?php

namespace App\Http\Integrations\Ticketmaster;

use App\Services\Integrations\TicketmasterRateLimiter;
use Illuminate\Http\Response as HttpResponse;
use Illuminate\Support\Carbon;
use Saloon\Http\Auth\QueryAuthenticator;
use Saloon\Http\Connector;
use Saloon\Http\PendingRequest;
use Saloon\Http\Response;
use Saloon\Traits\Plugins\AcceptsJson;
use Saloon\Traits\Plugins\AlwaysThrowOnErrors;

class TicketmasterConnector extends Connector
{
    use AcceptsJson;
    use AlwaysThrowOnErrors;

    public function __construct(
        private readonly TicketmasterRateLimiter $rateLimiter,
    ) {}

    public function resolveBaseUrl(): string
    {
        return config('koel.services.ticketmaster.endpoint');
    }

    public function boot(PendingRequest $pendingRequest): void
    {
        $this->rateLimiter->takeCallSlot();

        $pendingRequest
            ->middleware()
            ->onResponse(function (Response $response): void {
                if ($response->status() === HttpResponse::HTTP_TOO_MANY_REQUESTS) {
                    $this->rateLimiter->pauseUntil(Carbon::createFromTimestampMs((int) $response->header(
                        'Rate-Limit-Reset',
                    )));
                }
            });
    }

    protected function defaultAuth(): QueryAuthenticator
    {
        return new QueryAuthenticator('apikey', config('koel.services.ticketmaster.key'));
    }
}
