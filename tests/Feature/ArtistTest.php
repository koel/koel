<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Helpers\Ulid;
use App\Http\Resources\ArtistResource;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Embed;
use App\Models\Favorite;
use App\Models\Interaction;
use App\Models\Song;
use App\Values\EmbedOptions;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_admin;
use function Tests\create_user;
use function Tests\minimal_base64_encoded_image;
use function Tests\stored_image_name;

class ArtistTest extends TestCase
{
    #[Test]
    public function index(): void
    {
        Artist::factory()->createMany(10);

        $this->getAs('api/artists')->assertJsonStructure(ArtistResource::PAGINATION_JSON_STRUCTURE);

        $this->getAs('api/artists?sort=name&order=asc')->assertJsonStructure(ArtistResource::PAGINATION_JSON_STRUCTURE);

        $this->getAs(
            'api/artists?sort=created_at&order=desc&page=2',
        )->assertJsonStructure(ArtistResource::PAGINATION_JSON_STRUCTURE);

        $this->getAs(
            'api/artists?sort=favorite&order=desc',
        )->assertJsonStructure(ArtistResource::PAGINATION_JSON_STRUCTURE);

        $this->getAs(
            'api/artists?sort=rating&order=desc',
        )->assertJsonStructure(ArtistResource::PAGINATION_JSON_STRUCTURE);
    }

    #[Test]
    public function indexWithCursorReturnsCursorPagination(): void
    {
        Artist::factory()
            ->createMany(61)
            ->each(static function (Artist $artist): void {
                Album::factory()->for($artist)->createOne();
            });

        $response = $this->getAs(
            'api/artists?cursor=',
        )->assertJsonStructure(ArtistResource::CURSOR_PAGINATION_JSON_STRUCTURE);

        self::assertCount(60, $response->json('data'));
        self::assertNotNull($response->json('meta.next_cursor'));
        self::assertNull($response->json('meta.prev_cursor'));

        $secondPage = $this->getAs(
            'api/artists?cursor=' . $response->json('meta.next_cursor'),
        )->assertJsonStructure(ArtistResource::CURSOR_PAGINATION_JSON_STRUCTURE);

        self::assertCount(1, $secondPage->json('data'));
        self::assertNull($secondPage->json('meta.next_cursor'));
        self::assertNotNull($secondPage->json('meta.prev_cursor'));
    }

    #[Test]
    public function indexWithCursorTraversesAllSupportedSortsWithoutDuplicates(): void
    {
        Artist::factory()
            ->createMany(70)
            ->each(static function (Artist $artist): void {
                Album::factory()->for($artist)->createOne();
            });

        foreach (['name', 'created_at', 'rating', 'favorite'] as $sort) {
            $allIds = [];
            $cursor = '';
            $pages = 0;

            while ($cursor !== null && $pages < 5) {
                $pages++;
                $r = $this
                    ->getAs("api/artists?favorites_only=false&cursor={$cursor}&sort={$sort}&order=desc")
                    ->assertOk()
                    ->assertJsonStructure(ArtistResource::CURSOR_PAGINATION_JSON_STRUCTURE);

                $allIds = array_merge($allIds, collect($r->json('data'))->pluck('id')->all());
                $cursor = $r->json('meta.next_cursor');
            }

            self::assertCount(70, $allIds, "sort={$sort} returned wrong total");
            self::assertCount(70, array_unique($allIds), "sort={$sort} returned duplicates");
        }
    }

    #[Test]
    public function indexExcludesArtistsWithoutAlbums(): void
    {
        $albumArtist = Artist::factory()->createOne();
        Album::factory()->for($albumArtist)->createOne();

        $perTrackOnly = Artist::factory()->createOne();

        $ids = collect($this->getAs('api/artists')->json('data'))->pluck('id')->all();

        self::assertContains($albumArtist->id, $ids);
        self::assertNotContains($perTrackOnly->id, $ids);
    }

    #[Test]
    public function indexExcludesFeaturedArtistsOnSomeoneElsesAlbum(): void
    {
        // Album owned by `albumOwner`, with a track credited to `featuredArtist`.
        // featuredArtist has no album of their own → must be excluded.
        $albumOwner = Artist::factory()->createOne();
        $album = Album::factory()->for($albumOwner)->createOne();

        $featuredArtist = Artist::factory()->createOne();
        Song::factory()->for($album)->for($featuredArtist)->createOne();

        $ids = collect($this->getAs('api/artists')->json('data'))->pluck('id')->all();

        self::assertContains($albumOwner->id, $ids);
        self::assertNotContains($featuredArtist->id, $ids);
    }

    #[Test]
    public function indexIncludesCompilationCuratorEvenWithoutOwnTracks(): void
    {
        // The curator owns a compilation album but contributes no tracks themselves;
        // every song on the comp is credited to a different track artist. Curator
        // is still the album_artist → must be included. Track artist with no album
        // of their own → excluded.
        $curator = Artist::factory()->createOne();
        $compilation = Album::factory()->for($curator)->createOne();

        $trackArtist = Artist::factory()->createOne();
        Song::factory()->for($compilation)->for($trackArtist)->createOne();

        $ids = collect($this->getAs('api/artists')->json('data'))->pluck('id')->all();

        self::assertContains($curator->id, $ids);
        self::assertNotContains($trackArtist->id, $ids);
    }

    #[Test]
    public function show(): void
    {
        $this->getAs('api/artists/'
        . Artist::factory()->createOne()->id)->assertJsonStructure(ArtistResource::JSON_STRUCTURE);
    }

    #[Test]
    public function showUsesTheCoverOfTheUsersMostPlayedAlbumForAnArtistWithoutAnImage(): void
    {
        $user = create_user();
        $artist = Artist::factory()->createOne(['image' => '']);
        $favoriteAlbum = Album::factory()->for($artist)->createOne(['cover' => 'favorite.webp']);
        $otherAlbum = Album::factory()->for($artist)->createOne(['cover' => 'other.webp']);

        Interaction::factory()
            ->for($user)
            ->for(Song::factory()->for($favoriteAlbum)->createOne())
            ->createOne(['play_count' => 5]);
        Interaction::factory()->for(Song::factory()->for($otherAlbum)->createOne())->createOne(['play_count' => 50]);

        $this->getAs("api/artists/{$artist->id}", $user)->assertJsonPath(
            'album_cover',
            image_storage_url('favorite.webp'),
        );
    }

    #[Test]
    public function showUsesTheNewestAlbumCoverForAnArtistWithoutAnImageOrPlays(): void
    {
        $artist = Artist::factory()->createOne(['image' => '']);
        Album::factory()->for($artist)->createOne(['cover' => 'old.webp', 'created_at' => now()->subYear()]);
        Album::factory()->for($artist)->createOne(['cover' => 'new.webp', 'created_at' => now()]);
        Album::factory()->for($artist)->createOne(['cover' => '', 'created_at' => now()->addDay()]);

        $this->getAs("api/artists/{$artist->id}")->assertJsonPath('album_cover', image_storage_url('new.webp'));
    }

    #[Test]
    public function showLeavesOutTheAlbumCoverForAnArtistWithAnImage(): void
    {
        $artist = Artist::factory()->createOne();
        Album::factory()->for($artist)->createOne(['cover' => 'cover.webp']);

        $this->getAs("api/artists/{$artist->id}")->assertJsonPath('album_cover', null);
    }

    #[Test]
    public function showIncludesTheMusicBrainzIdentifier(): void
    {
        $artist = Artist::factory()->createOne(['mbid' => '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d']);

        $this->getAs("api/artists/{$artist->id}")->assertJsonPath('mbid', '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d');
    }

    #[Test]
    public function showOmitsTheMusicBrainzIdentifierWhenMusicBrainzIsDisabled(): void
    {
        config(['koel.services.musicbrainz.enabled' => false]);
        $artist = Artist::factory()->createOne(['mbid' => '4d1f7b6e-1d6e-4b3f-9a0d-8c2f1a5b6c7d']);

        $this->getAs("api/artists/{$artist->id}")->assertJsonMissingPath('mbid');
    }

    #[Test]
    public function updateWithImage(): void
    {
        $artist = Artist::factory()->createOne();

        $ulid = Ulid::freeze();

        $this
            ->putAs(
                "api/artists/{$artist->id}",
                [
                    'name' => 'Updated Artist Name',
                    'image' => minimal_base64_encoded_image(),
                ],
                create_admin(),
            )
            ->assertJsonStructure(ArtistResource::JSON_STRUCTURE)
            ->assertOk();

        $artist->refresh();

        self::assertEquals('Updated Artist Name', $artist->name);
        self::assertEquals(stored_image_name($ulid), $artist->image);
    }

    #[Test]
    public function updateWithDescription(): void
    {
        $artist = Artist::factory()->createOne();

        $this->putAs(
            "api/artists/{$artist->id}",
            [
                'name' => $artist->name,
                'description' => '<p>Formed in <strong>1981</strong>.</p><script>alert(1)</script>',
            ],
            create_admin(),
        )->assertJsonPath('description', '<p>Formed in <strong>1981</strong>.</p>');
    }

    #[Test]
    public function updateKeepingDescriptionIntact(): void
    {
        $artist = Artist::factory()->createOne(['description' => '<p>Mine</p>']);

        $this->putAs("api/artists/{$artist->id}", ['name' => 'Updated Artist Name'], create_admin())->assertOk();

        self::assertSame('<p>Mine</p>', $artist->refresh()->description);
    }

    #[Test]
    public function updateKeepingImageIntact(): void
    {
        $artist = Artist::factory()->createOne(['image' => 'neat-pose.webp']);

        $this
            ->putAs(
                "api/artists/{$artist->id}",
                [
                    'name' => 'Updated Artist Name',
                ],
                create_admin(),
            )
            ->assertJsonStructure(ArtistResource::JSON_STRUCTURE)
            ->assertOk();

        self::assertEquals('neat-pose.webp', $artist->refresh()->image);
    }

    #[Test]
    public function updateRemovingImage(): void
    {
        $artist = Artist::factory()->createOne(['image' => 'neat-pose.webp']);

        $this
            ->putAs(
                "api/artists/{$artist->id}",
                [
                    'name' => 'Updated Artist Name',
                    'image' => '',
                ],
                create_admin(),
            )
            ->assertJsonStructure(ArtistResource::JSON_STRUCTURE)
            ->assertOk();

        self::assertEmpty($artist->refresh()->image);
    }

    #[Test]
    public function updatingToExistingNameRespondsWithConflict(): void
    {
        $existingArtist = Artist::factory()->createOne(['name' => 'Maydup Nem']);
        $artist = Artist::factory()->for($existingArtist->user)->createOne();

        $this->putAs("api/artists/{$artist->id}", ['name' => 'Maydup Nem'], create_admin())->assertConflict();

        self::assertModelExists($artist);
    }

    #[Test]
    public function updatingToExistingNameWithMergeMergesIntoTheExistingArtist(): void
    {
        $existingArtist = Artist::factory()->createOne(['name' => 'Maydup Nem']);
        $artist = Artist::factory()->for($existingArtist->user)->createOne();
        $admin = create_admin();
        Favorite::factory()->for($admin)->for($artist, 'favoriteable')->createOne();

        $this
            ->putAs("api/artists/{$artist->id}", ['name' => 'Maydup Nem', 'merge' => true], $admin)
            ->assertOk()
            ->assertJsonPath('id', $existingArtist->id)
            ->assertJsonPath('favorite', true);

        self::assertModelMissing($artist);
    }

    #[Test]
    public function nonAdminCannotUpdateArtist(): void
    {
        $artist = Artist::factory()->createOne();

        $this->putAs(
            "api/artists/{$artist->id}",
            [
                'name' => 'Updated Name',
            ],
            create_user(),
        )->assertForbidden();
    }

    #[Test]
    public function showIncludesEditPermissionForAdmin(): void
    {
        $artist = Artist::factory()->createOne();

        $this->getAs("api/artists/{$artist->id}", create_admin())->assertJsonPath('permissions.edit', true);
    }

    #[Test]
    public function showIncludesEditPermissionForRegularUser(): void
    {
        $artist = Artist::factory()->createOne();

        $this->getAs("api/artists/{$artist->id}", create_user())->assertJsonPath('permissions.edit', false);
    }

    #[Test]
    public function showIncludesEditPermissionFalseForUnknownArtist(): void
    {
        $artist = Artist::factory()->createOne(['name' => Artist::UNKNOWN_NAME]);

        $this->getAs("api/artists/{$artist->id}", create_admin())->assertJsonPath('permissions.edit', false);
    }

    #[Test]
    public function showIncludesEditPermissionFalseForVariousArtists(): void
    {
        $artist = Artist::factory()->createOne(['name' => Artist::VARIOUS_NAME]);

        $this->getAs("api/artists/{$artist->id}", create_admin())->assertJsonPath('permissions.edit', false);
    }

    #[Test]
    public function embedPayloadOmitsPermissions(): void
    {
        $artist = Artist::factory()->createOne();
        $embed = Embed::factory()->createOne([
            'embeddable_type' => 'artist',
            'embeddable_id' => $artist->id,
        ]);

        $this
            ->getJson("api/embeds/{$embed->id}/" . EmbedOptions::make())
            ->assertSuccessful()
            ->assertJsonMissingPath('embed.embeddable.permissions');
    }
}
