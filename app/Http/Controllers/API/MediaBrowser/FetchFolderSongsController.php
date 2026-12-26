<?php

namespace App\Http\Controllers\API\MediaBrowser;

use App\Attributes\RequiresPlus;
use App\Http\Controllers\Controller;
use App\Http\Resources\SongFileResource;
use App\Http\Resources\SongFileResourceCollection;
use App\Repositories\FolderRepository;
use App\Repositories\SongRepository;

#[RequiresPlus]
class FetchFolderSongsController extends Controller
{
    public function __invoke(
        SongRepository $songRepository,
        FolderRepository $folderRepository,
    ): SongFileResourceCollection {
        $folder = $folderRepository->findOneByPublicId(request('folder'));

        if ($folder) {
            $this->authorize('browse', $folder);
        }

        return SongFileResource::collection($songRepository->getInFolder($folder));
    }
}
