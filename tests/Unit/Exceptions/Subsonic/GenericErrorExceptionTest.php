<?php

declare(strict_types=1);

namespace Tests\Unit\Exceptions\Subsonic;

use App\Exceptions\Subsonic\GenericErrorException;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class GenericErrorExceptionTest extends TestCase
{
    #[Test]
    public function mapsToSubsonicCodeZeroWithDefaultMessage(): void
    {
        $exception = new GenericErrorException();

        self::assertSame(0, $exception->getSubsonicErrorCode());
        self::assertSame('A generic error occurred.', $exception->getSubsonicErrorMessage());
    }
}
