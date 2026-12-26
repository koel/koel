<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Models\Organization;
use App\Models\Song;
use App\Services\Integrations\YouTubeService;
use Mockery;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class YouTubeTest extends TestCase
{
    private MockInterface $youTubeService;

    public function setUp(): void
    {
        parent::setUp();

        $this->youTubeService = $this->mock(YouTubeService::class);
    }

    #[Test]
    public function searchYouTubeVideos(): void
    {
        $song = Song::factory()->createOne();

        $this->youTubeService->expects('searchVideosRelatedToSong')->with(
            Mockery::on($song->is(...)),
            Mockery::on(Organization::default()->is(...)),
            'foo',
        );

        $this->getAs("/api/youtube/search/song/{$song->id}?pageToken=foo")->assertOk();
    }
}
