<?php

namespace App\Http\Controllers\Subsonic;

use App\Enums\PlayableType;
use App\Http\Controllers\Controller;
use App\Http\Responses\Subsonic\Resources\StarredResource;
use App\Http\Responses\Subsonic\SubsonicResponse;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\ArtistRepository;
use App\Repositories\SongRepository;
use Illuminate\Contracts\Auth\Authenticatable;

class GetStarred2Controller extends Controller
{
    protected const string RESPONSE_KEY = 'starred2';

    public function __construct(
        private readonly ArtistRepository $artistRepository,
        private readonly AlbumRepository $albumRepository,
        private readonly SongRepository $songRepository,
    ) {}

    /** @param User $user */
    public function __invoke(Authenticatable $user): SubsonicResponse
    {
        $artists = $this->artistRepository->getFavorites(user: $user)->loadCount('albums');
        $albums = $this->albumRepository->getFavorites(user: $user)->loadCount('songs')->loadSum('songs', 'length');
        $songs = $this->songRepository->getFavorites(scopedUser: $user, type: PlayableType::SONG);

        return SubsonicResponse::ok([
            static::RESPONSE_KEY => StarredResource::toArray($artists, $albums, $songs, $user),
        ]);
    }
}
