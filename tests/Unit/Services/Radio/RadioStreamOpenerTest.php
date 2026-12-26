<?php

declare(strict_types=1);

namespace Tests\Unit\Services\Radio;

use App\Services\Radio\RadioStreamOpener;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class RadioStreamOpenerTest extends TestCase
{
    #[Test]
    public function openAStream(): void
    {
        $stream = (new RadioStreamOpener())->open('php://memory', stream_context_create());

        self::assertIsResource($stream);
        fclose($stream);
    }

    #[Test]
    public function returnFalseInsteadOfWarningWhenTheStreamCannotBeOpened(): void
    {
        $missingFile = sys_get_temp_dir() . '/koel-missing-' . uniqid();

        self::assertFalse((new RadioStreamOpener())->open($missingFile, stream_context_create()));
    }
}
