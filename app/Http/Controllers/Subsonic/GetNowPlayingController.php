<?php

namespace App\Http\Controllers\Subsonic;

use App\Http\Controllers\Controller;
use App\Http\Responses\Subsonic\SubsonicResponse;
use stdClass;

class GetNowPlayingController extends Controller
{
    public function __invoke(): SubsonicResponse
    {
        return SubsonicResponse::ok(['nowPlaying' => new stdClass()]);
    }
}
