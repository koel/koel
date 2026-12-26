<?php

declare(strict_types=1);

namespace Tests\Unit\Services\ErrorReporting;

use App\Services\ErrorReporting\ErrorReportScrubber;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use RuntimeException;
use Sentry\Breadcrumb;
use Sentry\Event;
use Sentry\ExceptionDataBag;
use Tests\TestCase;

class ErrorReportScrubberTest extends TestCase
{
    #[Test]
    public function dropTheRequest(): void
    {
        $event = Event::createEvent();
        $event->setRequest([
            'url' => 'https://koel.test/play/123?t=secret-token',
            'query_string' => 't=secret-token',
            'headers' => ['X-Api-Key' => ['secret-key']],
            'data' => ['password' => 'hunter2'],
        ]);

        self::assertSame([], ErrorReportScrubber::scrub($event)->getRequest());
    }

    #[Test]
    public function dropTheQueryStringsOfOutgoingCalls(): void
    {
        $event = Event::createEvent();
        $event->setBreadcrumb([
            new Breadcrumb(Breadcrumb::LEVEL_INFO, Breadcrumb::TYPE_HTTP, 'http', null, [
                'url' => 'https://ws.audioscrobbler.com/2.0/',
                'http.query' => 'api_key=secret-key',
            ]),
        ]);

        $breadcrumb = ErrorReportScrubber::scrub($event)->getBreadcrumbs()[0];

        self::assertArrayNotHasKey('http.query', $breadcrumb->getMetadata());
        self::assertSame('https://ws.audioscrobbler.com/2.0/', $breadcrumb->getMetadata()['url']);
    }

    #[Test]
    public function redactSecretsInExceptionMessages(): void
    {
        $event = Event::createEvent();
        $event->setExceptions([new ExceptionDataBag(new RuntimeException('Login failed: password=hunter2, user=jo'))]);

        self::assertSame(
            'Login failed: password=[Filtered], user=jo',
            ErrorReportScrubber::scrub($event)->getExceptions()[0]->getValue(),
        );
    }

    /** @return array<string, array{string, string}> */
    public static function provideSecrets(): array
    {
        return [
            'query string token' => ['GET /play?token=abc123&x=1', 'GET /play?token=[Filtered]&x=1'],
            'api key with a colon' => ['api_key: abc123', 'api_key: [Filtered]'],
            'quoted secret' => ['secret="a b c"', 'secret=[Filtered]'],
            'quoted secret with an escaped quote' => ['secret="a \" b" rest', 'secret=[Filtered] rest'],
            'json field' => ['{"password":"hunter2","user":"jo"}', '{"password":[Filtered],"user":"jo"}'],
            'compound name' => [
                'access_token=abc123 db_password=hunter2',
                'access_token=[Filtered] db_password=[Filtered]',
            ],
            'url query' => [
                'cURL error 7 for https://ws.audioscrobbler.com/2.0/?method=auth.getSession&api_sig=abc123 failed',
                'cURL error 7 for https://ws.audioscrobbler.com/2.0/?[Filtered] failed',
            ],
            'long quoted secret' => [
                'token=hunter2 secret="' . str_repeat('a\"', 50_000) . '"',
                'token=[Filtered] secret=[Filtered]',
            ],
            'nothing secret' => ['Song not found', 'Song not found'],
        ];
    }

    #[Test]
    #[DataProvider('provideSecrets')]
    public function redact(string $text, string $expected): void
    {
        self::assertSame($expected, ErrorReportScrubber::redact($text));
    }
}
