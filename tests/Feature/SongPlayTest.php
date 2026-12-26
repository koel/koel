<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Responses\StreamedFileResponse;
use App\Models\Song;
use App\Services\Auth\TokenManager;
use App\Services\Streamer\Adapters\TranscodingStreamerAdapter;
use App\Values\CompositeToken;
use App\Values\RequestedStreamingConfig;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\Facades\DB;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;
use function Tests\test_path;

class SongPlayTest extends TestCase
{
    public function setUp(): void
    {
        parent::setUp();

        // Start output buffering to prevent binary data from being sent to the console during tests
        ob_start();
    }

    protected function tearDown(): void
    {
        ob_end_clean();

        parent::tearDown();
    }

    #[Test]
    public function serveTheExactRangeAsked(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $path = test_path('songs/blank.mp3');
        $song = Song::factory()->createOne(['path' => $path]);
        $size = filesize($path);

        $response = $this->get("play/{$song->id}?t=$token->audioToken", ['Range' => 'bytes=0-99']);

        $response
            ->assertStatus(Response::HTTP_PARTIAL_CONTENT)
            ->assertHeader('content-length', '100')
            ->assertHeader('content-range', "bytes 0-99/$size");

        self::assertSame(100, strlen($response->streamedContent()));
    }

    #[Test]
    public function answerSafarisTwoByteProbe(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $path = test_path('songs/blank.mp3');
        $song = Song::factory()->createOne(['path' => $path]);

        $this
            ->get("play/{$song->id}?t=$token->audioToken", ['Range' => 'bytes=0-1'])
            ->assertStatus(Response::HTTP_PARTIAL_CONTENT)
            ->assertHeader('content-length', '2')
            ->assertHeader('content-range', 'bytes 0-1/' . filesize($path));
    }

    #[Test]
    public function seekToTheBytesAskedFor(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $path = test_path('songs/blank.mp3');
        $song = Song::factory()->createOne(['path' => $path]);
        $offset = (int) (filesize($path) / 2);

        $response = $this->get("play/{$song->id}?t=$token->audioToken", [
            'Range' => "bytes=$offset-" . ($offset + 63),
        ]);

        $response->assertStatus(Response::HTTP_PARTIAL_CONTENT);

        self::assertSame(file_get_contents($path, offset: $offset, length: 64), $response->streamedContent());
    }

    #[Test]
    public function nameTheFileWithoutAskingBrowsersToSaveIt(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $song = Song::factory()->createOne(['path' => test_path('songs/blank.mp3')]);

        $this->get("play/{$song->id}?t=$token->audioToken")->assertOk()->assertHeader(
            'content-disposition',
            'inline; filename=blank.mp3',
        );
    }

    #[Test]
    public function refuseARangeThatStartsPastTheEnd(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $path = test_path('songs/blank.mp3');
        $song = Song::factory()->createOne(['path' => $path]);
        $size = filesize($path);

        $response = $this->get("play/{$song->id}?t=$token->audioToken", [
            'Range' => 'bytes=' . ($size + 1) . '-' . ($size + 64),
        ]);

        $response
            ->assertStatus(Response::HTTP_REQUESTED_RANGE_NOT_SATISFIABLE)
            ->assertHeader('content-range', "bytes */$size")
            ->assertHeader('content-length', '0');

        self::assertSame('', $response->streamedContent());
    }

    #[Test]
    public function serveTheWholeFileWhenNoRangeIsAsked(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $path = test_path('songs/blank.mp3');
        $song = Song::factory()->createOne(['path' => $path]);

        $this
            ->get("play/{$song->id}?t=$token->audioToken")
            ->assertOk()
            ->assertHeader('content-length', (string) filesize($path))
            ->assertHeader('accept-ranges', 'bytes');
    }

    #[Test]
    public function keepARangeRequestCheapOnQueries(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $song = Song::factory()->createOne(['path' => test_path('songs/blank.mp3')]);

        $this->get("play/{$song->id}?t=$token->audioToken", ['Range' => 'bytes=0-99']);
        Auth::forgetGuards();

        DB::enableQueryLog();

        $this->get("play/{$song->id}?t=$token->audioToken", [
            'Range' => 'bytes=100-199',
        ])->assertStatus(Response::HTTP_PARTIAL_CONTENT);

        self::assertCount(5, DB::getQueryLog());
    }

    #[Test]
    public function transcoding(): void
    {
        config(['koel.streaming.transcode_flac' => true]);
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $song = Song::factory()->createOne([
            'path' => '/tmp/blank.flac',
            'mime_type' => 'audio/flac',
        ]);

        $this
            ->mock(TranscodingStreamerAdapter::class)
            ->expects('stream')
            ->andReturn(new StreamedFileResponse(test_path('songs/blank.mp3')));

        $this->get("play/{$song->id}?t=$token->audioToken")->assertOk();

        config(['koel.streaming.transcode_flac' => false]);
    }

    #[Test]
    public function forceTranscoding(): void
    {
        $user = create_user();

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $song = Song::factory()->createOne(['path' => '/var/songs/blank.mp3']);

        $this
            ->mock(TranscodingStreamerAdapter::class)
            ->expects('stream')
            ->andReturn(new StreamedFileResponse(test_path('songs/blank.mp3')));

        $this->get("play/{$song->id}/1?t=$token->audioToken")->assertOk();
    }

    #[Test]
    public function forceTranscodingWithABitRateInTheUrl(): void
    {
        $user = create_user(['preferences' => ['transcode_quality' => 256]]);

        /** @var CompositeToken $token */
        $token = app(TokenManager::class)->createCompositeToken($user);
        $song = Song::factory()->createOne(['path' => '/var/songs/blank.mp3']);

        $this
            ->mock(TranscodingStreamerAdapter::class)
            ->expects('stream')
            ->withArgs(
                static fn (Song $streamedSong, RequestedStreamingConfig $config): bool => (
                    $streamedSong->is($song)
                    && $config->bitRate === 256
                ),
            )
            ->andReturn(new StreamedFileResponse(test_path('songs/blank.mp3')));

        $this->get("play/{$song->id}/1/128?t=$token->audioToken")->assertOk();
    }
}
