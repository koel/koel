<?php

namespace Tests\Integration\Services\SongStorages;

use App\Exceptions\MediaFolderUnavailableException;
use App\Exceptions\MediaPathNotSetException;
use App\Models\Setting;
use App\Models\Song;
use App\Services\SongStorages\LocalStorage;
use App\Services\Upload\UploadPathClaims;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Facades\File;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;
use function Tests\sandbox_path;
use function Tests\test_path;

class LocalStorageTest extends TestCase
{
    private LocalStorage $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(LocalStorage::class);
    }

    #[Test]
    public function storeUploadedFileWithMediaPathNotSet(): void
    {
        Setting::set('media_path', '');

        $this->expectException(MediaPathNotSetException::class);
        $this->service->storeUploadedFile(Mockery::mock(UploadedFile::class), create_user());
    }

    #[Test]
    public function storeUploadedFile(): void
    {
        Setting::set('media_path', sandbox_path('media'));
        File::copy(test_path('songs/full.mp3'), artifact_path('tmp/random/full.mp3'));

        $user = create_user();

        $reference = $this->service->storeUploadedFile(artifact_path('tmp/random/full.mp3'), $user);

        self::assertSame(sandbox_path("media/__KOEL_UPLOADS_\${$user->id}__/full.mp3"), $reference->location);
        self::assertSame($reference->location, $reference->localPath);
        self::assertTrue(app(UploadPathClaims::class)->isClaimed($reference->location));
    }

    #[Test]
    public function refuseUploadsToAnEmptyMediaFolderWhileTheLibraryHasSongsInIt(): void
    {
        $mediaPath = sys_get_temp_dir() . '/koel-unmounted-' . uniqid();
        File::ensureDirectoryExists($mediaPath);
        Setting::set('media_path', $mediaPath);
        Song::factory()->createOne(['path' => "$mediaPath/Artist/song.mp3"]);
        File::copy(test_path('songs/full.mp3'), artifact_path('tmp/random/full.mp3'));

        try {
            $this->service->storeUploadedFile(artifact_path('tmp/random/full.mp3'), create_user());
            self::fail('The upload went through.');
        } catch (MediaFolderUnavailableException) {
            self::assertTrue(File::isEmptyDirectory($mediaPath));
        } finally {
            File::deleteDirectory($mediaPath);
        }
    }

    #[Test]
    public function refuseUploadsToAMissingMediaFolderWhileTheLibraryHasSongsInIt(): void
    {
        $mediaPath = sys_get_temp_dir() . '/koel-missing-' . uniqid();
        Setting::set('media_path', $mediaPath);
        Song::factory()->createOne(['path' => "$mediaPath/Artist/song.mp3"]);
        File::copy(test_path('songs/full.mp3'), artifact_path('tmp/random/full.mp3'));

        $this->expectException(MediaFolderUnavailableException::class);

        $this->service->storeUploadedFile(artifact_path('tmp/random/full.mp3'), create_user());
    }

    #[Test]
    public function acceptTheFirstUploadIntoAnEmptyLibrary(): void
    {
        $mediaPath = sys_get_temp_dir() . '/koel-new-' . uniqid();
        File::ensureDirectoryExists($mediaPath);
        Setting::set('media_path', $mediaPath);
        File::copy(test_path('songs/full.mp3'), artifact_path('tmp/random/full.mp3'));

        $reference = $this->service->storeUploadedFile(artifact_path('tmp/random/full.mp3'), create_user());

        self::assertFileExists($reference->localPath);
        File::deleteDirectory($mediaPath);
    }

    #[Test]
    public function getFileSize(): void
    {
        self::assertSame(
            File::size(test_path('songs/full.mp3')),
            $this->service->getFileSize(test_path('songs/full.mp3')),
        );
    }

    #[Test]
    public function getFileSizeOfMissingFile(): void
    {
        self::assertNull($this->service->getFileSize(test_path('songs/missing.mp3')));
    }
}
