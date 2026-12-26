<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Models\Album;
use App\Services\Integrations\EncyclopediaService;
use App\Values\Album\AlbumInformation;
use Mockery;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class AlbumInformationTest extends TestCase
{
    #[Test]
    public function getInformation(): void
    {
        config(['koel.services.lastfm.key' => 'foo']);
        config(['koel.services.lastfm.secret' => 'geheim']);
        $album = Album::factory()->createOne();

        $lastfm = $this->mock(EncyclopediaService::class);
        $lastfm
            ->expects('getAlbumInformation')
            ->with(Mockery::on(static fn (Album $a) => $a->is($album)))
            ->andReturn(AlbumInformation::make(
                url: 'https://lastfm.com/album/foo',
                cover: 'https://lastfm.com/cover/foo',
                wiki: [
                    'summary' => 'foo',
                    'full' => 'bar',
                ],
                tracks: [
                    [
                        'title' => 'foo',
                        'length' => 123,
                        'url' => 'https://lastfm.com/track/foo',
                    ],
                    [
                        'title' => 'bar',
                        'length' => 456,
                        'url' => 'https://lastfm.com/track/bar',
                    ],
                ],
            ));

        $this->getAs("api/albums/{$album->id}/information")->assertJsonStructure(AlbumInformation::JSON_STRUCTURE);
    }

    #[Test]
    public function getWithoutLastfmStillReturnsValidStructure(): void
    {
        config(['koel.services.lastfm.key' => null]);
        config(['koel.services.lastfm.secret' => null]);

        $this->getAs(
            'api/albums/' . Album::factory()->createOne()->id . '/information',
        )->assertJsonStructure(AlbumInformation::JSON_STRUCTURE);
    }

    #[Test]
    public function showTheUsersDescriptionInsteadOfTheFetchedOne(): void
    {
        config(['koel.services.lastfm.key' => null]);
        config(['koel.services.lastfm.secret' => null]);

        $album = Album::factory()->createOne(['description' => '<p>My own words</p>']);

        $this
            ->getAs("api/albums/{$album->id}/information")
            ->assertJsonPath('wiki.summary', '<p>My own words</p>')
            ->assertJsonPath('wiki.full', '<p>My own words</p>');
    }
}
