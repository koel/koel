<?php

declare(strict_types=1);

namespace Tests\Unit\Repositories;

use App\Enums\TaggableType;
use App\Models\Song;
use App\Repositories\TaggableRepository;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class TaggableRepositoryTest extends TestCase
{
    #[Test]
    public function leaveEpisodesOutOfTaggableSongs(): void
    {
        $song = Song::factory()->createOne();
        $episode = Song::factory()->asEpisode()->createOne();

        $taggables = app(TaggableRepository::class)->getMany(TaggableType::PLAYABLE, [$song->id, $episode->id]);

        self::assertSame([$song->id], $taggables->modelKeys());
    }
}
