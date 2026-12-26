<?php

declare(strict_types=1);

namespace Tests\Unit\Casts\Podcast;

use App\Models\Song;
use PhanAn\Poddle\Values\EpisodeMetadata;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class EpisodeMetadataCastTest extends TestCase
{
    #[Test]
    public function dropAnEpisodeLinkThatIsNotAWebLink(): void
    {
        $episode = Song::factory()
            ->asEpisode()
            ->createOne([
                'episode_metadata' => EpisodeMetadata::fromArray(['link' => 'javascript:alert(1)']),
            ]);

        self::assertNull($episode->refresh()->episode_metadata->link);
    }
}
