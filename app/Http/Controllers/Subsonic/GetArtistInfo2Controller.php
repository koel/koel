<?php

namespace App\Http\Controllers\Subsonic;

use App\Http\Controllers\Controller;
use App\Http\Requests\Subsonic\IdRequest;
use App\Http\Responses\Subsonic\Resources\ArtistInfoResource;
use App\Http\Responses\Subsonic\SubsonicResponse;
use App\Repositories\ArtistRepository;
use App\Services\Integrations\EncyclopediaService;
use Illuminate\Support\Arr;
use stdClass;

class GetArtistInfo2Controller extends Controller
{
    protected const string RESPONSE_KEY = 'artistInfo2';

    public function __construct(
        private readonly ArtistRepository $artistRepository,
        private readonly EncyclopediaService $encyclopedia,
    ) {}

    public function __invoke(IdRequest $request): SubsonicResponse
    {
        $artist = $this->artistRepository->getOne($request->id);
        $info = $this->encyclopedia->getArtistInformation($artist);

        return SubsonicResponse::ok([
            static::RESPONSE_KEY => Arr::whereNotNull(
                $info ? ArtistInfoResource::toArray($info) : [],
            ) ?: new stdClass(),
        ]);
    }
}
