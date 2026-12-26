<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\SongResource;
use App\Models\Song;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class EpisodeTest extends TestCase
{
    #[Test]
    public function fetchEpisode(): void
    {
        $episode = Song::factory()->asEpisode()->createOne();

        $this->getAs("api/songs/{$episode->id}")->assertJsonStructure(SongResource::JSON_STRUCTURE);
    }
}
