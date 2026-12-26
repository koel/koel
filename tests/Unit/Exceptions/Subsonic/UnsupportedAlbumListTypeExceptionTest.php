<?php

declare(strict_types=1);

namespace Tests\Unit\Exceptions\Subsonic;

use App\Exceptions\Subsonic\UnsupportedAlbumListTypeException;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class UnsupportedAlbumListTypeExceptionTest extends TestCase
{
    #[Test]
    public function mapsToSubsonicCodeZeroWithItsMessage(): void
    {
        $exception = UnsupportedAlbumListTypeException::create('byMood');

        self::assertSame(0, $exception->getSubsonicErrorCode());
        self::assertSame('Unsupported album list type: byMood', $exception->getSubsonicErrorMessage());
    }
}
