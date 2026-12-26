<?php

namespace App\Http\Controllers\API\Upload;

use App\Attributes\DisabledInDemo;
use App\Facades\Dispatcher;
use App\Http\Controllers\Controller;
use App\Http\Requests\API\Upload\CompletePresignedUploadRequest;
use App\Jobs\HandlePresignedSongUploadJob;
use App\Models\Song;
use App\Models\User;
use App\Repositories\AlbumRepository;
use App\Repositories\SongRepository;
use App\Responses\SongUploadResponse;
use App\Services\SongStorages\Contracts\IssuesPresignedUploadUrls;
use App\Services\SongStorages\SongStorage;
use Illuminate\Contracts\Auth\Authenticatable;
use Illuminate\Foundation\Bus\PendingDispatch;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;

#[DisabledInDemo]
class CompletePresignedUploadController extends Controller
{
    /** @param User $user */
    public function __invoke(
        SongStorage $storage,
        AlbumRepository $albumRepository,
        SongRepository $songRepository,
        CompletePresignedUploadRequest $request,
        Authenticatable $user,
    ): Response|JsonResponse {
        $this->authorize('upload', User::class);
        $storage->assertSupported();

        abort_unless(
            $storage instanceof IssuesPresignedUploadUrls,
            Response::HTTP_NOT_IMPLEMENTED,
            'This storage does not support presigned uploads.',
        );

        abort_unless($storage->ownsUploadKey($request->key, $user), Response::HTTP_FORBIDDEN);

        $location = $storage->locationFromKey($request->key);

        abort_if(
            (bool) $songRepository->findOneByPath($location),
            Response::HTTP_CONFLICT,
            'This upload has already been completed.',
        );

        abort_if(
            $storage->sizeOfUpload($request->key) > config('koel.upload.presigned_max_size'),
            Response::HTTP_REQUEST_ENTITY_TOO_LARGE,
            'The uploaded file is too large.',
        );

        $storage->moveUploadOutOfPending($request->key);

        /** @var Song|PendingDispatch $dispatchedResult */
        $dispatchedResult = Dispatcher::dispatch(new HandlePresignedSongUploadJob($location, $request->key, $user));

        if (!$dispatchedResult instanceof Song) {
            return response()->noContent(Response::HTTP_ACCEPTED);
        }

        $song = $songRepository->getOne($dispatchedResult->id);
        $album = $albumRepository->getOne($song->album_id);

        return SongUploadResponse::make(song: $song, album: $album)->toResponse();
    }
}
