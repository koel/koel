<?php

declare(strict_types=1);

namespace Tests\Integration\Jobs;

use App\Enums\SongStorageType;
use App\Jobs\ExtractSongFolderStructureJob;
use App\Models\Folder;
use App\Models\Setting;
use App\Models\Song;
use App\Services\MediaBrowser;
use Illuminate\Contracts\Queue\Job;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class ExtractSongFolderStructureJobTest extends TestCase
{
    #[Test]
    public function queuedJobSeesFoldersDeletedByAnotherProcess(): void
    {
        Setting::set('media_path', $this->mediaPath);
        $browser = app(MediaBrowser::class);

        $browser->maybeCreateFolderStructureForSong(Song::factory()->createOne([
            'path' => "$this->mediaPath/foo/bar.mp3",
            'storage' => SongStorageType::LOCAL,
        ]));

        Song::query()->delete();
        Folder::query()->delete();

        $song = Song::factory()->createOne([
            'path' => "$this->mediaPath/foo/baz.mp3",
            'storage' => SongStorageType::LOCAL,
        ]);

        $job = new ExtractSongFolderStructureJob($song);
        $job->setJob(Mockery::mock(Job::class));
        $job->handle($browser);

        self::assertModelExists($song->folder);
    }
}
