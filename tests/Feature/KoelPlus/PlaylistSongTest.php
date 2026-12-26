<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus;

use App\Http\Resources\CollaborativeSongResource;
use App\Models\Song;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_playlist;
use function Tests\create_user;

class PlaylistSongTest extends PlusTestCase
{
    #[Test]
    public function getSongsInCollaborativePlaylist(): void
    {
        $playlist = create_playlist();
        $playlist->addPlayables(Song::factory()->public()->count(2)->create());

        $collaborator = create_user();
        $playlist->addCollaborator($collaborator);

        $this
            ->getAs("api/playlists/{$playlist->id}/songs", $collaborator)
            ->assertSuccessful()
            ->assertJsonStructure([0 => CollaborativeSongResource::JSON_STRUCTURE])
            ->assertJsonCount(2);
    }

    #[Test]
    public function privateSongsDoNotShowUpInCollaborativePlaylist(): void
    {
        $playlist = create_playlist();
        $playlist->addPlayables(Song::factory()->public()->count(2)->create());
        $privateSong = Song::factory()->private()->createOne();
        $playlist->addPlayables($privateSong);

        $collaborator = create_user();
        $playlist->addCollaborator($collaborator);

        $this
            ->getAs("api/playlists/{$playlist->id}/songs", $collaborator)
            ->assertSuccessful()
            ->assertJsonStructure([0 => CollaborativeSongResource::JSON_STRUCTURE])
            ->assertJsonCount(2)
            ->assertJsonMissing(['id' => $privateSong->id]);
    }

    #[Test]
    public function collaboratorCanAddSongs(): void
    {
        $playlist = create_playlist();
        $collaborator = create_user();
        $playlist->addCollaborator($collaborator);
        $songs = Song::factory()->for($collaborator, 'owner')->count(2)->create();

        $this->postAs(
            "api/playlists/{$playlist->id}/songs",
            ['songs' => $songs->modelKeys()],
            $collaborator,
        )->assertSuccessful();

        $playlist->refresh();
        $songs->each(static fn (Song $song) => self::assertTrue($playlist->playables->contains($song)));
    }

    #[Test]
    public function addedSongInAnotherPlaylistIsReturnedOnceWithThisPlaylistCollaboration(): void
    {
        $song = Song::factory()->public()->createOne();

        $otherPlaylist = create_playlist();
        $otherPlaylist->addPlayables($song);

        $playlist = create_playlist();
        $collaborator = create_user();
        $playlist->addCollaborator($collaborator);

        $this
            ->postAs("api/playlists/{$playlist->id}/songs", ['songs' => [$song->id]], $collaborator)
            ->assertSuccessful()
            ->assertJsonCount(1)
            ->assertJsonPath('0.collaboration.user.id', $collaborator->public_id);
    }

    #[Test]
    public function collaboratorCanRemoveSongs(): void
    {
        $playlist = create_playlist();
        $collaborator = create_user();
        $playlist->addCollaborator($collaborator);
        $songs = Song::factory()->for($collaborator, 'owner')->count(2)->create();
        $playlist->addPlayables($songs);

        $this->deleteAs(
            "api/playlists/{$playlist->id}/songs",
            ['songs' => $songs->modelKeys()],
            $collaborator,
        )->assertSuccessful();

        $playlist->refresh();
        $songs->each(static fn (Song $song) => self::assertFalse($playlist->playables->contains($song)));
    }
}
