<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Helpers\Ulid;
use App\Http\Resources\RadioStationResource;
use App\Models\Organization;
use App\Models\RadioStation;
use Illuminate\Http\Client\Request;
use Illuminate\Support\Facades\Http;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_admin;
use function Tests\create_user;
use function Tests\minimal_base64_encoded_image;
use function Tests\stored_image_name;

class RadioStationTest extends TestCase
{
    public function setUp(): void
    {
        parent::setUp();

        Http::fake(['*' => Http::response('', 200, ['Content-Type' => 'audio/mpeg'])]);
    }

    #[Test]
    public function createWithPrivateUrlDoesNotProbeIt(): void
    {
        // bail on the validation rules must stop HasAudioContentType from probing
        // a URL that SafeUrl has already rejected. Without bail, the HEAD/GET
        // probe lands on the private host — SSRF (GHSA-jr4p-4xjh-fwvw).
        $user = create_user();

        $this->postAs(
            '/api/radio/stations',
            [
                'url' => 'http://127.0.0.1/stream',
                'name' => 'Internal',
            ],
            $user,
        )->assertUnprocessable();

        Http::assertNotSent(static fn (Request $request): bool => str_contains($request->url(), '127.0.0.1'));
    }

    #[Test]
    public function create(): void
    {
        $user = create_user();

        $ulid = Ulid::freeze();

        $this
            ->postAs(
                '/api/radio/stations',
                [
                    'url' => 'https://example.com/stream',
                    'name' => 'Test Radio Station',
                    'logo' => minimal_base64_encoded_image(),
                    'description' => 'A test radio station',
                    'is_public' => true,
                ],
                $user,
            )
            ->assertCreated()
            ->assertJsonStructure(RadioStationResource::JSON_STRUCTURE);

        $this->assertDatabaseHas(RadioStation::class, [
            'url' => 'https://example.com/stream',
            'name' => 'Test Radio Station',
            'logo' => stored_image_name($ulid),
            'description' => 'A test radio station',
            'is_public' => true,
            'user_id' => $user->id,
        ]);
    }

    #[Test]
    public function updateKeepingLogoIntact(): void
    {
        $station = RadioStation::factory()->createOne([
            'logo' => 'neat-logo.webp',
        ]);

        $this
            ->putAs(
                "/api/radio/stations/{$station->id}",
                [
                    'url' => 'https://example.com/updated-stream',
                    'name' => 'Updated Radio Station',
                    'description' => 'An updated test radio station',
                    'is_public' => false,
                ],
                $station->user,
            )
            ->assertOk()
            ->assertJsonStructure(RadioStationResource::JSON_STRUCTURE);

        $station->refresh();

        self::assertEquals('neat-logo.webp', $station->logo);
        self::assertEquals('https://example.com/updated-stream', $station->url);
        self::assertEquals('Updated Radio Station', $station->name);
        self::assertEquals('An updated test radio station', $station->description);
        self::assertFalse($station->is_public);
    }

    #[Test]
    public function updateWithNewLogo(): void
    {
        $station = RadioStation::factory()->createOne();

        $ulid = Ulid::freeze();

        $this
            ->putAs(
                "/api/radio/stations/{$station->id}",
                [
                    'url' => 'https://example.com/updated-stream',
                    'name' => 'Updated Radio Station',
                    'logo' => minimal_base64_encoded_image(),
                    'is_public' => true,
                ],
                $station->user,
            )
            ->assertOk()
            ->assertJsonStructure(RadioStationResource::JSON_STRUCTURE);

        self::assertSame(stored_image_name($ulid), $station->refresh()->logo);
    }

    #[Test]
    public function updateRemovingLogo(): void
    {
        $station = RadioStation::factory()->createOne();

        $this
            ->putAs(
                "/api/radio/stations/{$station->id}",
                [
                    'url' => 'https://example.com/updated-stream',
                    'name' => 'Updated Radio Station',
                    'logo' => '',
                    'is_public' => true,
                ],
                $station->user,
            )
            ->assertOk()
            ->assertJsonStructure(RadioStationResource::JSON_STRUCTURE);

        self::assertEmpty($station->refresh()->logo);
    }

    #[Test]
    public function normalNonAdminCannotUpdate(): void
    {
        $station = RadioStation::factory()->createOne();
        $data = [
            'url' => 'https://example.com/updated-stream',
            'name' => 'Updated Radio Station',
            'logo' => null,
            'description' => 'An updated test radio station',
            'is_public' => false,
        ];

        $this->putAs("/api/radio/stations/{$station->id}", $data, create_user())->assertForbidden();
    }

    #[Test]
    public function adminFromSameOrgCanUpdate(): void
    {
        $station = RadioStation::factory()->createOne();
        $data = [
            'url' => 'https://example.com/updated-stream',
            'name' => 'Updated Radio Station',
            'logo' => null,
            'description' => 'An updated test radio station',
            'is_public' => false,
        ];

        $this->putAs("/api/radio/stations/{$station->id}", $data, create_admin())->assertOk();
    }

    #[Test]
    public function adminFromOtherOrgCannotUpdate(): void
    {
        $station = RadioStation::factory()->createOne();
        $data = [
            'url' => 'https://example.com/updated-stream',
            'name' => 'Updated Radio Station',
            'logo' => null,
            'description' => 'An updated test radio station',
            'is_public' => false,
        ];

        $this->putAs("/api/radio/stations/{$station->id}", $data, create_admin([
            'organization_id' => Organization::factory(),
        ]))->assertForbidden();
    }

    #[Test]
    public function listAll(): void
    {
        $user = create_user();
        $ownStation = RadioStation::factory()->for($user)->createOne();
        $publicStation = RadioStation::factory()->createOne(['is_public' => true]);

        // Non-public station should not be included
        RadioStation::factory()->count(2)->create(['is_public' => false]);

        // Public station but in another organization should not be included
        RadioStation::factory()->createOne([
            'is_public' => true,
            'user_id' => create_user(['organization_id' => Organization::factory()])->id,
        ]);

        $this
            ->getAs('/api/radio/stations', $user)
            ->assertOk()
            ->assertJsonStructure(['*' => RadioStationResource::JSON_STRUCTURE])
            ->assertJsonCount(2, '*')
            ->assertJsonFragment(['id' => $ownStation->id])
            ->assertJsonFragment(['id' => $publicStation->id]);
    }

    #[Test]
    public function destroy(): void
    {
        $station = RadioStation::factory()->createOne();

        $this->deleteAs("/api/radio/stations/{$station->id}", [], $station->user)->assertNoContent();

        $this->assertModelMissing($station);
    }

    #[Test]
    public function nonAdminCannotDelete(): void
    {
        $station = RadioStation::factory()->createOne();

        $this->deleteAs("/api/radio/stations/{$station->id}", [], create_user())->assertForbidden();
    }

    #[Test]
    public function adminFromOtherOrgCannotDelete(): void
    {
        $station = RadioStation::factory()->createOne();

        $this->deleteAs("/api/radio/stations/{$station->id}", [], create_admin([
            'organization_id' => Organization::factory(),
        ]))->assertForbidden();
    }

    #[Test]
    public function adminFromSameOrgCanDelete(): void
    {
        $station = RadioStation::factory()->createOne();

        $this->deleteAs("/api/radio/stations/{$station->id}", [], create_admin())->assertNoContent();

        $this->assertModelMissing($station);
    }

    #[Test]
    public function listingIncludesEditAndDeletePermissionsForOwner(): void
    {
        $user = create_user();
        RadioStation::factory()->for($user)->createOne();

        $this
            ->getAs('/api/radio/stations', $user)
            ->assertJsonCount(1, '*')
            ->assertJsonPath('0.permissions.edit', true)
            ->assertJsonPath('0.permissions.delete', true);
    }

    #[Test]
    public function listingIncludesEditAndDeletePermissionsForAdminInSameOrg(): void
    {
        RadioStation::factory()->createOne(['is_public' => true]);

        $this
            ->getAs('/api/radio/stations', create_admin())
            ->assertJsonCount(1, '*')
            ->assertJsonPath('0.permissions.edit', true)
            ->assertJsonPath('0.permissions.delete', true);
    }

    #[Test]
    public function listingDeniesEditAndDeletePermissionsForRandomUser(): void
    {
        RadioStation::factory()->createOne(['is_public' => true]);

        $this
            ->getAs('/api/radio/stations', create_user())
            ->assertJsonCount(1, '*')
            ->assertJsonPath('0.permissions.edit', false)
            ->assertJsonPath('0.permissions.delete', false);
    }

    #[Test]
    public function createRejectsAUrlTheUserAlreadyHas(): void
    {
        $station = RadioStation::factory()->createOne(['url' => 'https://example.com/stream']);

        $this->postAs(
            '/api/radio/stations',
            ['url' => 'https://example.com/stream', 'name' => 'Copy'],
            $station->user,
        )->assertJsonValidationErrors('url');
    }

    #[Test]
    public function updateRejectsAnotherStationsUrl(): void
    {
        $station = RadioStation::factory()->createOne(['url' => 'https://example.com/one']);
        RadioStation::factory()->for($station->user)->createOne(['url' => 'https://example.com/two']);

        $this->putAs(
            "/api/radio/stations/{$station->id}",
            ['url' => 'https://example.com/two', 'name' => 'One'],
            $station->user,
        )->assertJsonValidationErrors('url');
    }

    #[Test]
    public function updateAllowsKeepingTheStationsOwnUrl(): void
    {
        $station = RadioStation::factory()->createOne(['url' => 'https://example.com/one']);

        $this->putAs(
            "/api/radio/stations/{$station->id}",
            ['url' => 'https://example.com/one', 'name' => 'Renamed'],
            $station->user,
        )->assertOk();
    }
}
