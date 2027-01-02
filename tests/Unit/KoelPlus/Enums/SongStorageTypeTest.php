<?php

declare(strict_types=1);

namespace Tests\Unit\KoelPlus\Enums;

use App\Enums\SongStorageType;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

class SongStorageTypeTest extends PlusTestCase
{
    #[Test]
    public function supported(): void
    {
        self::assertTrue(
            collect(SongStorageType::cases())->every(static fn (SongStorageType $type): bool => $type->supported()),
        );
    }
}
