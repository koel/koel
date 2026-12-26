<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Transcoding;

use App\Enums\SongStorageType;
use App\Helpers\Ulid;
use App\Models\Song;
use App\Models\Transcode;
use App\Services\SongStorages\S3CompatibleStorage;
use App\Services\Transcoding\CloudTranscodingStrategy;
use App\Services\Transcoding\Transcoder;
use Illuminate\Support\Facades\File;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class CloudTranscodingStrategyTest extends TestCase
{
    private CloudTranscodingStrategy $strategy;
    private MockInterface|Transcoder $transcoder;

    public function setUp(): void
    {
        parent::setUp();

        $this->transcoder = $this->mock(Transcoder::class);
        $this->strategy = app(CloudTranscodingStrategy::class);
    }

    #[Test]
    public function getTranscodeLocation(): void
    {
        $song = Song::factory()->createOne([
            'path' => 's3://bucket/key.flac',
            'storage' => SongStorageType::S3,
        ]);

        $storage = $this->mock(S3CompatibleStorage::class);

        $ulid = Ulid::freeze();
        $songPresignedUrl = 'https://s3.song.presigned.url/key.flac';
        $tmpDestination = artifact_path("tmp/$ulid.m4a", ensureDirectoryExists: false);
        $transcodeKey = "transcodes/128/$ulid.m4a";
        $transcodePresignedUrl = "https://s3.song.presigned.url/transcodes/128/$ulid.m4a";

        $storage->expects('getPresignedUrl')->with('key.flac')->andReturn($songPresignedUrl);
        $storage->expects('getPresignedUrl')->with($transcodeKey)->andReturn($transcodePresignedUrl);
        $storage->expects('uploadToStorage')->with($transcodeKey, $tmpDestination);

        $this->transcoder->expects('transcode')->with($songPresignedUrl, $tmpDestination, 128, null);

        File::expects('ensureDirectoryExists')->with(dirname($tmpDestination));
        File::expects('hash')->with($tmpDestination)->andReturn('mocked-checksum');
        File::expects('delete')->with($tmpDestination);
        File::expects('size')->with($tmpDestination)->andReturn(1_024);

        $transcodedPath = $this->strategy->getTranscodeLocation($song, 128);

        self::assertSame($transcodePresignedUrl, $transcodedPath);

        $this->assertDatabaseHas(Transcode::class, [
            'song_id' => $song->id,
            'location' => $transcodeKey,
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
            'file_size' => 1_024,
        ]);
    }

    #[Test]
    public function getFromDatabaseRecord(): void
    {
        $song = Song::factory()->createOne([
            'path' => 's3://bucket/key.flac',
            'storage' => SongStorageType::S3,
        ]);

        Transcode::factory()->for($song)->createOne([
            'location' => 'transcodes/128/some-ulid.m4a',
            'bit_rate' => 128,
        ]);

        $storage = $this->mock(S3CompatibleStorage::class);

        $storage
            ->expects('getPresignedUrl')
            ->with('transcodes/128/some-ulid.m4a')
            ->andReturn('https://s3.song.presigned.url/transcodes/128/some-ulid.m4a');

        $this->transcoder->expects('transcode')->never();

        self::assertSame('https://s3.song.presigned.url/transcodes/128/some-ulid.m4a', $this->strategy->getTranscodeLocation(
            $song,
            128,
        ));
    }

    #[Test]
    public function transcodeFromALocalCopyWithoutFetchingTheSong(): void
    {
        $song = Song::factory()->createOne([
            'path' => 's3://bucket/key.flac',
            'storage' => SongStorageType::S3,
        ]);

        $storage = $this->mock(S3CompatibleStorage::class);

        $ulid = Ulid::freeze();
        $tmpDestination = artifact_path("tmp/$ulid.m4a", ensureDirectoryExists: false);
        $transcodeKey = "transcodes/128/$ulid.m4a";

        $storage->expects('getPresignedUrl')->with('key.flac')->never();
        $storage->expects('getPresignedUrl')->with($transcodeKey)->andReturn('https://s3.song.presigned.url/transcode');
        $storage->expects('uploadToStorage')->with($transcodeKey, $tmpDestination);

        $this->transcoder->expects('transcode')->with('/tmp/upload/song.flac', $tmpDestination, 128, null);

        File::expects('ensureDirectoryExists')->with(dirname($tmpDestination));
        File::expects('hash')->with($tmpDestination)->andReturn('mocked-checksum');
        File::expects('delete')->with($tmpDestination);
        File::expects('size')->with($tmpDestination)->andReturn(1_024);

        $this->strategy->getTranscodeLocation($song, 128, '/tmp/upload/song.flac');
    }
}
