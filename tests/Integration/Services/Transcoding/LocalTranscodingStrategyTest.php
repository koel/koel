<?php

declare(strict_types=1);

namespace Tests\Integration\Services\Transcoding;

use App\Helpers\Ulid;
use App\Models\Song;
use App\Models\Transcode;
use App\Services\Transcoding\LocalTranscodingStrategy;
use App\Services\Transcoding\Transcoder;
use App\Values\Transcoding\PreviewSection;
use Illuminate\Contracts\Cache\LockTimeoutException;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Sleep;
use Mockery;
use Mockery\MockInterface;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class LocalTranscodingStrategyTest extends TestCase
{
    private LocalTranscodingStrategy $strategy;
    private MockInterface|Transcoder $transcoder;

    public function setUp(): void
    {
        parent::setUp();

        $this->transcoder = $this->mock(Transcoder::class);
        $this->strategy = app(LocalTranscodingStrategy::class);
    }

    #[Test]
    public function getTranscodedLocation(): void
    {
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);

        $ulid = Ulid::freeze();

        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        $this->transcoder->expects('transcode')->with('/path/to/song.flac', $destination, 128, null);

        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('size')->with($destination)->andReturn(1_024);

        $transcodedPath = $this->strategy->getTranscodeLocation($song, 128);

        $this->assertDatabaseHas(Transcode::class, [
            'song_id' => $song->id,
            'location' => $destination,
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
            'file_size' => 1_024,
        ]);

        self::assertSame($transcodedPath, $destination);
    }

    #[Test]
    public function createAPreviewBesideAFullTranscodeOfTheSameBitRate(): void
    {
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac', 'length' => 300]);
        $fullTranscode = Transcode::factory()->for($song)->createOne(['bit_rate' => 64]);

        $ulid = Ulid::freeze();
        $destination = artifact_path("transcodes/64/$ulid.m4a", ensureDirectoryExists: false);

        $this->transcoder->expects('transcode')->with(
            '/path/to/song.flac',
            $destination,
            64,
            Mockery::on(
                static fn (PreviewSection $section): bool => $section->start === 100.0 && $section->duration === 30.0,
            ),
        );

        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('size')->with($destination)->andReturn(256);

        self::assertSame($destination, $this->strategy->getPreviewLocation($song));

        $this->assertDatabaseHas(Transcode::class, [
            'song_id' => $song->id,
            'location' => $destination,
            'bit_rate' => 64,
            'is_preview' => true,
        ]);

        self::assertFalse($fullTranscode->refresh()->is_preview);
    }

    #[Test]
    public function neverServeAPreviewAsAFullTranscode(): void
    {
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);
        $preview = Transcode::factory()->asPreview()->for($song)->createOne(['bit_rate' => 128]);

        $ulid = Ulid::freeze();
        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        $this->transcoder->expects('transcode')->with('/path/to/song.flac', $destination, 128, null);

        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('size')->with($destination)->andReturn(1_024);

        self::assertSame($destination, $this->strategy->getTranscodeLocation($song, 128));
        self::assertNotSame($destination, $preview->refresh()->location);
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
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);

        $ulid = Ulid::freeze();
        $transcode = Transcode::factory()->for($song)->createOne([
            'location' => '/path/to/transcode.m4a',
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
        ]);

        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        File::expects('isReadable')->with('/path/to/transcode.m4a')->andReturn(false);
        File::expects('delete')->with('/path/to/transcode.m4a');
        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('size')->with($destination)->andReturn(1_024);

        $this->transcoder->expects('transcode')->with('/path/to/song.flac', $destination, 128, null);

        $transcodedLocation = $this->strategy->getTranscodeLocation($song, 128);

        self::assertSame($destination, $transcodedLocation);
        self::assertSame($transcode->refresh()->location, $transcodedLocation);
    }

    #[Test]
    public function retranscodeIfFileSizeDiffersFromRecord(): void
    {
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);

        $ulid = Ulid::freeze();
        Transcode::factory()->for($song)->createOne([
            'location' => '/path/to/transcode.m4a',
            'bit_rate' => 128,
            'hash' => 'mocked-checksum',
            'file_size' => 1_024,
        ]);

        $destination = artifact_path("transcodes/128/$ulid.m4a", ensureDirectoryExists: false);

        File::expects('isReadable')->with('/path/to/transcode.m4a')->andReturn(true);
        File::expects('size')->with('/path/to/transcode.m4a')->andReturn(512);
        File::expects('delete')->with('/path/to/transcode.m4a');
        File::expects('hash')->with($destination)->andReturn('mocked-checksum');
        File::expects('ensureDirectoryExists')->with(dirname($destination));
        File::expects('size')->with($destination)->andReturn(1_024);

        $this->transcoder->expects('transcode')->with('/path/to/song.flac', $destination, 128, null);

        self::assertSame($destination, $this->strategy->getTranscodeLocation($song, 128));
    }

    #[Test]
    public function holdTheSongsTranscodeLockWhileTranscoding(): void
    {
        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);
        $lockKey = cache_key('transcode', $song->id, 128);

        File::expects('ensureDirectoryExists');
        File::expects('hash')->andReturn('mocked-checksum');
        File::expects('size')->andReturn(1_024);

        $this->transcoder
            ->expects('transcode')
            ->andReturnUsing(static function () use ($lockKey): void {
                self::assertFalse(Cache::lock($lockKey, 10)->get());
            });

        $this->strategy->getTranscodeLocation($song, 128);

        self::assertTrue(Cache::lock($lockKey, 10)->get());
    }

    #[Test]
    public function neverTranscodeWithoutTheLock(): void
    {
        $this->freezeTime();
        Sleep::fake(syncWithCarbon: true);

        $song = Song::factory()->createOne(['path' => '/path/to/song.flac']);
        Cache::lock(cache_key('transcode', $song->id, 128), 600)->get();

        $this->transcoder->expects('transcode')->never();
        $this->expectException(LockTimeoutException::class);

        $this->strategy->getTranscodeLocation($song, 128);
    }
}
