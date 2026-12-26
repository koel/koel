<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Models\DuplicateUpload;
use App\Models\Setting;
use App\Services\LibrarySummaryService;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\File;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;
use function Tests\sandbox_path;
use function Tests\test_path;

class DuplicateUploadActionTest extends TestCase
{
    #[Test]
    public function unauthenticatedUserCannotKeepDuplicate(): void
    {
        $upload = DuplicateUpload::factory()->createOne();

        $this->json('post', "api/duplicate-uploads/{$upload->id}")->assertUnauthorized();
    }

    #[Test]
    public function unauthenticatedUserCannotKeepAllDuplicates(): void
    {
        $this->json('post', 'api/duplicate-uploads')->assertUnauthorized();
    }

    #[Test]
    public function unauthenticatedUserCannotDiscardDuplicate(): void
    {
        $upload = DuplicateUpload::factory()->createOne();

        $this->json('delete', "api/duplicate-uploads/{$upload->id}")->assertUnauthorized();
    }

    #[Test]
    public function unauthenticatedUserCannotDiscardAllDuplicates(): void
    {
        $this->json('delete', 'api/duplicate-uploads')->assertUnauthorized();
    }

    #[Test]
    public function cannotKeepOtherUsersDuplicate(): void
    {
        $owner = create_user();
        $other = create_user();
        $upload = DuplicateUpload::factory()->for($owner)->createOne();

        $this->postAs("api/duplicate-uploads/{$upload->id}", [], $other)->assertForbidden();
    }

    #[Test]
    public function cannotDiscardOtherUsersDuplicate(): void
    {
        $owner = create_user();
        $other = create_user();
        $upload = DuplicateUpload::factory()->for($owner)->createOne();

        $this->deleteAs("api/duplicate-uploads/{$upload->id}", [], $other)->assertForbidden();

        $this->assertDatabaseHas('duplicate_uploads', ['id' => $upload->id]);
    }

    #[Test]
    public function discardSingleDuplicate(): void
    {
        $user = create_user();
        $upload = DuplicateUpload::factory()->for($user)->createOne();

        $this->deleteAs("api/duplicate-uploads/{$upload->id}", [], $user)->assertNoContent();

        $this->assertDatabaseMissing('duplicate_uploads', ['id' => $upload->id]);
    }

    #[Test]
    public function discardAllDoesNotAffectOtherUsers(): void
    {
        $user = create_user();
        $other = create_user();

        DuplicateUpload::factory()->for($user)->createMany([[], []]);
        DuplicateUpload::factory()->for($other)->createMany([[], [], []]);

        $this->deleteAs('api/duplicate-uploads', [], $user)->assertNoContent();

        self::assertSame(0, DuplicateUpload::query()->where('user_id', $user->id)->count());
        self::assertSame(3, DuplicateUpload::query()->where('user_id', $other->id)->count());
    }

    #[Test]
    public function keepSingleDuplicate(): void
    {
        Setting::set('media_path', sandbox_path('media'));

        $user = create_user();
        $songPath = sandbox_path('media/keep-test.mp3');
        File::copy(test_path('songs/full.mp3'), $songPath);

        $upload = DuplicateUpload::factory()->for($user)->createOne(['location' => $songPath]);

        $this->postAs("api/duplicate-uploads/{$upload->id}", [], $user)->assertJsonStructure(['song', 'album']);

        $this->assertDatabaseMissing('duplicate_uploads', ['id' => $upload->id]);
    }

    #[Test]
    public function keptUntaggedDuplicateIsTitledAfterTheUploadedFile(): void
    {
        Setting::set('media_path', sandbox_path('media'));

        $user = create_user();
        $songPath = sandbox_path('media/abc123_Untagged Song.mp3');
        File::copy(test_path('songs/blank.mp3'), $songPath);

        $upload = DuplicateUpload::factory()->for($user)->createOne([
            'location' => $songPath,
            'file_name' => 'Untagged Song.mp3',
        ]);

        $this->postAs("api/duplicate-uploads/{$upload->id}", [], $user)->assertJsonPath('song.title', 'Untagged Song');
    }

    #[Test]
    public function keepingADuplicateBeingKeptElsewhereKeepsNothing(): void
    {
        $user = create_user();
        $upload = DuplicateUpload::factory()->for($user)->createOne();
        Cache::lock("keep-duplicate-upload.$upload->id")->get();

        $this->postAs("api/duplicate-uploads/{$upload->id}", [], $user)->assertNotFound();

        $this->assertDatabaseHas('duplicate_uploads', ['id' => $upload->id]);
    }

    #[Test]
    public function keepingADuplicateRefreshesTheSongCount(): void
    {
        Setting::set('media_path', sandbox_path('media'));

        $user = create_user();
        $songPath = sandbox_path('media/keep-count-test.mp3');
        File::copy(test_path('songs/full.mp3'), $songPath);
        $upload = DuplicateUpload::factory()->for($user)->createOne(['location' => $songPath]);
        $librarySummaryService = app(LibrarySummaryService::class);

        $songCountBeforeKeeping = $librarySummaryService->getSongCount($user);

        $this->postAs("api/duplicate-uploads/{$upload->id}", [], $user)->assertSuccessful();

        self::assertSame($songCountBeforeKeeping + 1, $librarySummaryService->getSongCount($user));
    }

    #[Test]
    public function keepAllDuplicates(): void
    {
        Setting::set('media_path', sandbox_path('media'));

        $user = create_user();

        foreach (range(1, 2) as $i) {
            $songPath = sandbox_path("media/keep-all-test-{$i}.mp3");
            File::copy(test_path('songs/full.mp3'), $songPath);
            DuplicateUpload::factory()->for($user)->createOne(['location' => $songPath]);
        }

        $this
            ->postAs('api/duplicate-uploads', [], $user)
            ->assertSuccessful()
            ->assertJsonStructure([['song', 'album']]);

        self::assertSame(0, DuplicateUpload::query()->where('user_id', $user->id)->count());
    }
}
