<?php

declare(strict_types=1);

namespace Tests\Feature\Subsonic;

use App\Models\Album;
use App\Services\Integrations\EncyclopediaService;
use App\Values\Album\AlbumInformation;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class GetAlbumInfo2Test extends TestCase
{
    #[Test]
    public function returnsNotesFromEncyclopedia(): void
    {
        $user = create_user();
        $album = Album::factory()->for($user)->createOne();

        $this
            ->mock(EncyclopediaService::class)
            ->expects('getAlbumInformation')
            ->andReturn(AlbumInformation::make(
                url: 'https://www.last.fm/album/Foo',
                cover: 'https://example.test/cover.jpg',
                wiki: ['summary' => 'About the album', 'full' => 'Full text'],
            ));

        $this
            ->getJson("/rest/getAlbumInfo2.view?apiKey={$user->subsonic_api_key}&f=json&id={$album->id}")
            ->assertOk()
            ->assertJsonPath('subsonic-response.albumInfo.notes', 'About the album')
            ->assertJsonPath('subsonic-response.albumInfo.lastFmUrl', 'https://www.last.fm/album/Foo')
            ->assertJsonPath('subsonic-response.albumInfo.smallImageUrl', 'https://example.test/cover.jpg');
    }

    #[Test]
    public function writesNotesAsChildElementsInXml(): void
    {
        $user = create_user();
        $album = Album::factory()->for($user)->createOne();

        $this
            ->mock(EncyclopediaService::class)
            ->expects('getAlbumInformation')
            ->andReturn(AlbumInformation::make(url: 'https://www.last.fm/album/Foo', wiki: [
                'summary' => 'About the album',
                'full' => 'Full text',
            ]));

        $response = $this->get("/rest/getAlbumInfo2.view?apiKey={$user->subsonic_api_key}&id={$album->id}");
        $xml = simplexml_load_string($response->getContent());

        self::assertSame('About the album', (string) $xml->albumInfo->notes);
        self::assertSame('https://www.last.fm/album/Foo', (string) $xml->albumInfo->lastFmUrl);
    }

    #[Test]
    public function returnsEmptyWhenEncyclopediaReturnsNull(): void
    {
        $user = create_user();
        $album = Album::factory()->for($user)->createOne();

        $this->mock(EncyclopediaService::class)->expects('getAlbumInformation')->andReturnNull();

        $response = $this->getJson(
            "/rest/getAlbumInfo2.view?apiKey={$user->subsonic_api_key}&f=json&id={$album->id}",
        )->assertOk();

        // Asserted against the raw body on purpose: json_decode() maps both {} and [] to an
        // empty PHP array, so assertJsonPath() cannot tell them apart and would pass either way.
        self::assertStringContainsString('"albumInfo":{}', $response->getContent());
    }

    #[Test]
    public function returnsEmptyAlbumInfoElementInXmlWhenEncyclopediaReturnsNull(): void
    {
        $user = create_user();
        $album = Album::factory()->for($user)->createOne();

        $this->mock(EncyclopediaService::class)->expects('getAlbumInformation')->andReturnNull();

        $response = $this->get("/rest/getAlbumInfo2.view?apiKey={$user->subsonic_api_key}&id={$album->id}")->assertOk();

        $xml = simplexml_load_string($response->getContent());

        self::assertCount(1, $xml->albumInfo);
    }
}
