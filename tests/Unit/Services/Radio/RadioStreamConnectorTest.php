<?php

declare(strict_types=1);

namespace Tests\Unit\Services\Radio;

use App\Services\Network\Network;
use App\Services\Radio\RadioStreamConnector;
use App\Services\Radio\RadioStreamOpener;
use Illuminate\Support\Arr;
use Mockery;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class RadioStreamConnectorTest extends TestCase
{
    private Network|MockInterface $network;
    private RadioStreamOpener|MockInterface $opener;
    private RadioStreamConnector $connector;

    public function setUp(): void
    {
        parent::setUp();

        $this->network = Mockery::mock(Network::class);
        $this->opener = Mockery::mock(RadioStreamOpener::class);
        $this->connector = new RadioStreamConnector($this->network, $this->opener);
    }

    #[Test]
    public function connectRefusesUnsafeUrl(): void
    {
        $this->network->expects('resolveUrlToPublicIps')->with('http://127.0.0.1/stream')->andReturn([]);
        $this->opener->expects('open')->never();

        self::assertFalse($this->connector->connect('http://127.0.0.1/stream'));
    }

    #[Test]
    public function connectsToTheValidatedAddressRatherThanResolvingAgain(): void
    {
        $stream = fopen('php://memory', 'r');
        $this->network
            ->expects('resolveUrlToPublicIps')
            ->with('http://rebind.test:8000/stream')
            ->andReturn([
                '203.0.113.7',
            ]);

        $this->opener
            ->expects('open')
            ->withArgs(
                static fn (string $url, mixed $context): bool => (
                    $url === 'http://203.0.113.7:8000/stream'
                    && str_contains(self::headersOf($context), 'Host: rebind.test:8000')
                    && str_contains(self::headersOf($context), 'Icy-MetaData: 1')
                ),
            )
            ->andReturn($stream);

        self::assertSame($stream, $this->connector->connect('http://rebind.test:8000/stream'));
    }

    #[Test]
    public function retriesWithoutIcyMetadataWhenTheStationRejectsIt(): void
    {
        $stream = fopen('php://memory', 'r');
        $this->network->expects('resolveUrlToPublicIps')->andReturn(['203.0.113.7']);

        $this->opener
            ->expects('open')
            ->withArgs(static fn (string $url, mixed $context): bool => str_contains(
                self::headersOf($context),
                'Icy-MetaData: 1',
            ))
            ->andReturnFalse();

        $this->opener
            ->expects('open')
            ->withArgs(
                static fn (string $url, mixed $context): bool => (
                    !str_contains(self::headersOf($context), 'Icy-MetaData')
                    && str_contains(self::headersOf($context), 'Host: rebind.test:8000')
                ),
            )
            ->andReturn($stream);

        self::assertSame($stream, $this->connector->connect('http://rebind.test:8000/stream'));
    }

    /** @param resource $context */
    private static function headersOf(mixed $context): string
    {
        return (string) Arr::get(stream_context_get_options($context), 'http.header', '');
    }
}
