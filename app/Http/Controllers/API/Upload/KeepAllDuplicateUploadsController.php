<?php

namespace App\Http\Controllers\API\Upload;

use App\Attributes\DisabledInDemo;
use App\Http\Controllers\Controller;
use App\Models\Song;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\DuplicateUploadRepository;
use App\Repositories\SongRepository;
use App\Responses\SongUploadResponse;
use App\Services\Upload\DuplicateUploadService;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Support\Collection;

#[DisabledInDemo]
class KeepAllDuplicateUploadsController extends Controller
{
    /** @param User $user */
    public function __invoke(
        DuplicateUploadRepository $repository,
        DuplicateUploadService $service,
        SongRepository $songRepository,
        AlbumRepository $albumRepository,
        Authenticatable $user,
    ): Collection {
        return $service->keep($repository->getAllForUser($user))->map(static function (Song $song) use (
            $songRepository,
            $albumRepository,
        ): SongUploadResponse {
            $populatedSong = $songRepository->getOne($song->id);
            $album = $albumRepository->getOne($populatedSong->album_id);

            return SongUploadResponse::make(song: $populatedSong, album: $album);
        });
    }
}
