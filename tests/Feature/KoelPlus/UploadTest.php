<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Models\Setting;
use App\Models\Song;
use Illuminate\Http\UploadedFile;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_guest;
use function Tests\create_user;
use function Tests\sandbox_path;
use function Tests\test_path;

class UploadTest extends PlusTestCase
{
    private UploadedFile $file;

    public function setUp(): void
    {
        parent::setUp();

        Setting::set('media_path', sandbox_path('media'));
        $this->file = UploadedFile::fromFile(test_path('songs/full.mp3'), 'song.mp3'); //@phpstan-ignore-line
    }

    #[Test]
    public function upload(): void
    {
        $user = create_user();

        $this->postAs('api/upload', ['file' => $this->file], $user)->assertSuccessful();
        self::assertDirectoryExists(sandbox_path("media/__KOEL_UPLOADS_\${$user->id}__"));
        self::assertFileExists(sandbox_path("media/__KOEL_UPLOADS_\${$user->id}__/song.mp3"));

        /** @var Song $song */
        $song = Song::query()->latest()->first();
        self::assertSame($song->owner_id, $user->id);
        self::assertFalse($song->is_public);
    }

    #[Test]
    public function guestsCannotUpload(): void
    {
        $guest = create_guest();

        $this->postAs('api/upload', ['file' => $this->file], $guest)->assertForbidden();

        $this->assertDatabaseMissing(Song::class, ['owner_id' => $guest->id]);
    }
}
