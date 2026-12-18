<?php

namespace Tests\Unit\Models;

use App\Models\Podcast;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class PodcastTest extends TestCase
{
    #[Test]
    public function dropALinkThatIsNotAWebLink(): void
    {
        $podcast = Podcast::factory()->createOne(['link' => 'javascript:alert(1)']);

        self::assertSame('', $podcast->refresh()->link);
    }
}
