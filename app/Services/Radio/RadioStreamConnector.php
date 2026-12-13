<?php

namespace App\Services\Radio;

use App\Services\Network\Network;
use Illuminate\Support\Uri;

class RadioStreamConnector
{
    public function __construct(
        private readonly Network $network,
        private readonly RadioStreamOpener $opener,
    ) {}

    /**
     * Open a stream to the radio station URL, requesting ICY metadata.
     * Falls back to a plain connection if the ICY request fails.
     *
     * @return resource|false
     */
    public function connect(string $url): mixed
    {
        $publicIps = $this->network->resolveUrlToPublicIps($url);

        if (!$publicIps) {
            return false;
        }

        // fopen() resolves the host itself, so validating the URL and then handing fopen()
        // the same hostname leaves a window for the answer to change to a private address
        // in between. Dial the address that was validated and carry the original host in
        // the Host header and the TLS peer name, the way SafeHttp pins curl via
        // CURLOPT_RESOLVE. Redirects stay off, so this is the only host ever contacted.
        $uri = Uri::of($url);
        $host = $uri->host();
        $port = $uri->port();
        $hostHeader = $port === null ? $host : "$host:$port";
        $pinnedUrl = (string) $uri->withHost(self::formatHostForUrl($publicIps[0]));

        $httpOptions = [
            'timeout' => 5,
            'follow_location' => 0,
            'max_redirects' => 0,
        ];

        $sslOptions = [
            'peer_name' => $host,
            'SNI_enabled' => true,
        ];

        $context = stream_context_create([
            'http' => ['header' => "Icy-MetaData: 1\r\nHost: $hostHeader\r\n", ...$httpOptions],
            'ssl' => $sslOptions,
        ]);

        $plainContext = stream_context_create([
            'http' => ['header' => "Host: $hostHeader\r\n", ...$httpOptions],
            'ssl' => $sslOptions,
        ]);

        return $this->opener->open($pinnedUrl, $context) ?: $this->opener->open($pinnedUrl, $plainContext);
    }

    private static function formatHostForUrl(string $ip): string
    {
        return str_contains($ip, ':') ? "[$ip]" : $ip;
    }
}
