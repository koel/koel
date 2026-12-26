<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Transcoding;

use App\Enums\SongStorageType;
use App\Helpers\Ulid;
use App\Models\Song;
use App\Models\Transcode;
use App\Services\SongStorages\SftpStorage;
use App\Services\Transcoding\RemoteDiskTranscodingStrategy;
use App\Services\Transcoding\Transcoder;
use Illuminate\Support\Facades\File;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class RemoteDiskTranscodingStrategyTest extends TestCase
{
    private MockInterface|Transcoder $transcoder;
    private MockInterface|SftpStorage $storage;
    private RemoteDiskTranscodingStrategy $strategy;

    public function setUp(): void
    {
        parent::setUp();

        $this->transcoder = $this->mock(Transcoder::class);
        $this->storage = $this->mock(SftpStorage::class);
        $this->strategy = app(RemoteDiskTranscodingStrategy::class, ['storage' => $this->storage]);
    }

    #[Test]
    public function getTranscodeLocation(): void
    {
        $song = Song::factory()->createOne([
            'path' => 'sftp://remote/path/to/song.flac',
            'storage' => SongStorageType::SFTP,
        ]);

        $ulid = Ulid::freeze();
        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        $this->storage->expects('copyToLocal')->with('remote/path/to/song.flac')->andReturn('/tmp/song.flac');

        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('size')->with($destination)->andReturn(1_024);

        $this->transcoder->expects('transcode')->with('/tmp/song.flac', $destination, 128, null);

        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('delete')->with('/tmp/song.flac');

        $this->strategy->getTranscodeLocation($song, 128);

        $this->assertDatabaseHas(Transcode::class, [
            'song_id' => $song->id,
            'location' => $destination,
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
            'file_size' => 1_024,
        ]);
    }

    #[Test]
    public function getFromDatabaseRecord(): void
    {
        $this->transcoder->expects('transcode')->never();
        $transcode = Transcode::factory()->createOne([
            'location' => '/path/to/transcode.m4a',
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
            'file_size' => 1_024,
        ]);

        File::expects('isReadable')->with('/path/to/transcode.m4a')->andReturn(true);
        File::expects('size')->with('/path/to/transcode.m4a')->andReturn(1_024);
        File::expects('hash')->never();

        $transcodedPath = $this->strategy->getTranscodeLocation($transcode->song, $transcode->bit_rate);

        self::assertSame($transcode->location, $transcodedPath);
    }

    #[Test]
    public function retranscodeIfRecordIsInvalid(): void
    {
        $song = Song::factory()->createOne([
            'path' => 'sftp://remote/path/to/song.flac',
            'storage' => SongStorageType::SFTP,
        ]);

        $ulid = Ulid::freeze();
        $transcode = Transcode::factory()->for($song)->createOne([
            'location' => '/path/to/transcode.m4a',
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
        ]);

        File::expects('isReadable')->with('/path/to/transcode.m4a')->andReturn(false);
        File::expects('delete')->with('/path/to/transcode.m4a');

        $this->storage->expects('copyToLocal')->with('remote/path/to/song.flac')->andReturn('/tmp/song.flac');

        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        File::expects('ensureDirectoryExists')->with(dirname($destination));

        $this->transcoder->expects('transcode')->with('/tmp/song.flac', $destination, 128, null);

        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('size')->with($destination)->andReturn(1_024);
        File::expects('delete')->with('/tmp/song.flac');

        $this->strategy->getTranscodeLocation($song, 128);
        self::assertSame($destination, $transcode->refresh()->location);
    }

    #[Test]
    public function transcodeFromALocalCopyAndLeaveItToTheCaller(): void
    {
        $song = Song::factory()->createOne([
            'path' => 'sftp://remote/path/to/song.flac',
            'storage' => SongStorageType::SFTP,
        ]);

        $ulid = Ulid::freeze();
        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        $this->storage->expects('copyToLocal')->never();

        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('size')->with($destination)->andReturn(1_024);
        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('delete')->never();

        $this->transcoder->expects('transcode')->with('/tmp/upload/song.flac', $destination, 128, null);

        $this->strategy->getTranscodeLocation($song, 128, '/tmp/upload/song.flac');
    }
}
