<?php

declare(strict_types=1);

namespace Tests\Unit;

use Illuminate\Http\Request;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class HelperTest extends TestCase
{
    #[Test]
    public function baseUrlPointsAtTheApplicationEvenWhenAssetsAreServedFromElsewhere(): void
    {
        url()->useAssetOrigin('https://cdn.example.com');

        self::assertSame('https://cdn.example.com/', asset(''));
        self::assertSame('http://localhost/', base_url());
    }

    #[Test]
    public function baseUrlFollowsTheHostTheRequestCameIn(): void
    {
        url()->setRequest(Request::create('http://music.example.com/'));

        self::assertSame('http://music.example.com/', base_url());
    }

    #[Test]
    public function appUrlIgnoresTheHostTheRequestCameIn(): void
    {
        config(['app.url' => 'https://music.example.com/']);
        url()->setRequest(Request::create('http://evil.example/'));

        self::assertSame('https://music.example.com/#/reset-password/payload', app_url('/#/reset-password/payload'));
        self::assertSame('https://music.example.com/', app_url());
    }

    #[Test]
    public function clientUrlUsesAHashWithoutCleanUrls(): void
    {
        config(['app.url' => 'https://music.example.com', 'koel.clean_urls.enabled' => false]);

        self::assertSame('https://music.example.com/#/albums/123', client_url('/albums/123'));
    }

    #[Test]
    public function clientUrlUsesAPlainPathWithCleanUrls(): void
    {
        config(['app.url' => 'https://music.example.com/koel', 'koel.clean_urls.enabled' => true]);

        self::assertSame('https://music.example.com/koel/albums/123', client_url('albums/123'));
    }

    #[Test]
    public function artisanCommandRunsArtisanWithPhp(): void
    {
        self::assertSame(
            ['/usr/bin/php', base_path('artisan'), 'koel:scan'],
            artisan_command(['koel:scan'], '/usr/bin/php'),
        );
    }

    #[Test]
    public function artisanCommandRunsArtisanThroughTheFrankenPhpCli(): void
    {
        self::assertSame(
            ['/opt/koel/frankenphp', 'php-cli', base_path('artisan'), 'koel:scan'],
            artisan_command(['koel:scan'], '/opt/koel/frankenphp'),
        );
    }

    /** @return array<string, array{?string, ?string}> */
    public static function provideWebUrlCases(): array
    {
        return [
            'http' => ['http://example.com', 'http://example.com'],
            'https in capitals' => ['HTTPS://example.com', 'HTTPS://example.com'],
            'script' => ['javascript:alert(1)', null],
            'script after spaces' => ['  javascript:alert(1)', null],
            'data' => ['data:text/html,hi', null],
            'relative' => ['/episodes/1', null],
            'null' => [null, null],
        ];
    }

    #[Test]
    #[DataProvider('provideWebUrlCases')]
    public function webUrlKeepsOnlyWebLinks(?string $url, ?string $expected): void
    {
        self::assertSame($expected, web_url($url));
    }
}
