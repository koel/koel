<?php

declare(strict_types=1);

namespace Tests\Integration\Services;

use App\Models\RadioStation;
use App\Models\Tag;
use App\Services\RadioService;
use App\Values\Radio\RadioStationCreateData;
use App\Values\Radio\RadioStationUpdateData;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_user;

class RadioServiceTest extends TestCase
{
    private RadioService $service;

    public function setUp(): void
    {
        parent::setUp();

        $this->service = app(RadioService::class);
    }

    #[Test]
    public function createRadioStation(): void
    {
        $user = create_user();

        $station = $this->service->createRadioStation(
            RadioStationCreateData::make(
                url: 'https://example.com/stream',
                name: 'Test Radio',
                description: 'A test radio station',
                isPublic: true,
            ),
            $user,
        );

        self::assertSame('Test Radio', $station->name);
        self::assertSame('https://example.com/stream', $station->url);
        self::assertTrue($station->is_public);
        self::assertSame('A test radio station', $station->description);
        self::assertSame($user->id, $station->user_id);
        self::assertNull($station->logo);
    }

    #[Test]
    public function updateRadioStation(): void
    {
        $station = RadioStation::factory()->createOne();

        $updatedStation = $this->service->updateRadioStation($station, RadioStationUpdateData::make(
            name: 'Updated Radio',
            url: 'https://example.com/new-stream',
            description: 'An updated test radio station',
        ));

        self::assertSame('Updated Radio', $updatedStation->name);
        self::assertSame('https://example.com/new-stream', $updatedStation->url);
        self::assertFalse($updatedStation->is_public);
        self::assertSame('An updated test radio station', $updatedStation->description);
    }

    #[Test]
    public function deleteRadioStationDeletesTheTagsLeftEmpty(): void
    {
        $station = RadioStation::factory()->createOne();
        $tag = Tag::factory()->createOne();
        $tag->radioStations()->attach($station);

        $this->service->deleteRadioStation($station);

        self::assertModelMissing($tag);
    }

    #[Test]
    public function deleteRadioStationsByUserDeletesTheTagsLeftEmpty(): void
    {
        $station = RadioStation::factory()->createOne();
        $tag = Tag::factory()->createOne();
        $tag->radioStations()->attach($station);

        $this->service->deleteRadioStationsByUser($station->user);

        self::assertModelMissing($tag);
    }
}
