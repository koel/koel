<?php

namespace App\Services\Upload;

use Illuminate\Support\Facades\Cache;

class UploadPathClaims
{
    private const int CLAIM_SECONDS = 600;

    public function claim(string $path): void
    {
        Cache::put(self::cacheKey($path), true, self::CLAIM_SECONDS);
    }

    public function release(string $path): void
    {
        Cache::forget(self::cacheKey($path));
    }

    public function isClaimed(string $path): bool
    {
        return Cache::has(self::cacheKey($path));
    }

    private static function cacheKey(string $path): string
    {
        return cache_key('upload path claim', $path);
    }
}
