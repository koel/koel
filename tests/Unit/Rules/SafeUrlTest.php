<?php

declare(strict_types=1);

namespace Tests\Unit\Rules;

use App\Rules\SafeUrl;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use PHPUnit\Framework\Attributes\Test;
use RuntimeException;
use Tests\TestCase;

class SafeUrlTest extends TestCase
{
    private SafeUrl $rule;

    public function setUp(): void
    {
        parent::setUp();
        $this->rule = new SafeUrl();
    }

    private function passes(string $url): bool
    {
        $failed = false;

        $this->rule->validate('url', $url, static function () use (&$failed): void { // @phpstan-ignore argument.type
            $failed = true;
        });

        return !$failed;
    }

    #[Test]
    public function rejectsPrivateIpAddresses(): void
    {
        self::assertFalse($this->passes('http://127.0.0.1/feed'));
        self::assertFalse($this->passes('http://10.0.0.1/feed'));
        self::assertFalse($this->passes('http://192.168.1.1/feed'));
        self::assertFalse($this->passes('http://172.16.0.1/feed'));
    }

    #[Test]
    public function rejectsLoopbackAddress(): void
    {
        Http::fake(['*' => Http::response()]);

        self::assertFalse($this->passes('http://127.0.0.1/feed'));
        self::assertFalse($this->passes('http://[::1]/feed'));

        Http::assertNothingSent();
    }

    #[Test]
    public function rejectsOctalEncodedLoopback(): void
    {
        // ip-lib reads the first octet as decimal and sees a public 177.0.0.1, while the
        // resolver reads it as octal and reaches 127.0.0.1.
        Http::fake(['*' => Http::response()]);

        self::assertFalse($this->passes('http://0177.0.0.1/feed'));

        Http::assertNothingSent();
    }

    #[Test]
    public function rejectsNonHttpSchemes(): void
    {
        self::assertFalse($this->passes('ftp://example.com/feed'));
        self::assertFalse($this->passes('file:///etc/passwd'));
        self::assertFalse($this->passes('gopher://example.com/feed'));
    }

    #[Test]
    public function rejectsUrlsWithNoHost(): void
    {
        self::assertFalse($this->passes('http:///path'));
    }

    #[Test]
    public function acceptsPublicIpUrls(): void
    {
        Http::fake(['*' => Http::response()]);

        self::assertTrue($this->passes('https://8.8.8.8/feed'));
        self::assertTrue($this->passes('http://1.1.1.1/feed.xml'));
    }

    #[Test]
    public function rejectsUnreachableUrls(): void
    {
        Http::fake(static fn (): never => throw new RuntimeException('Connection refused'));

        self::assertFalse($this->passes('https://8.8.8.8/feed'));
    }

    #[Test]
    public function rejectsUrlsRedirectingToPrivateHost(): void
    {
        // The 302 to a private host must be caught by the on_redirect validator
        // before Guzzle issues the follow-up request to 127.0.0.1.
        //
        // Use 8.8.8.8 as the initial host so Network::isPublicHost short-circuits
        // on the IP-literal path and never touches DNS — the test must not depend
        // on whether 'public.example.com' resolves in the test environment.
        Http::fake([
            '8.8.8.8/*' => Http::response('', 302, ['Location' => 'http://127.0.0.1/admin']),
            '*' => Http::response('', 200),
        ]);

        self::assertFalse($this->passes('https://8.8.8.8/feed'));

        Http::assertNotSent(static fn (Request $request): bool => str_contains($request->url(), '127.0.0.1'));
    }
}
