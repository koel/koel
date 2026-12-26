<?php

namespace App\Http\Controllers\Subsonic;

use App\Http\Controllers\Controller;
use App\Http\Responses\Subsonic\SubsonicResponse;

class GetOpenSubsonicExtensionsController extends Controller
{
    /**
     * @see https://opensubsonic.netlify.app/docs/endpoints/getopensubsonicextensions/
     * @see https://opensubsonic.netlify.app/docs/extensions/
     */
    private const array EXTENSIONS = [
        ['name' => 'apiKeyAuthentication', 'versions' => [1]],
        ['name' => 'songLyrics', 'versions' => [1]],
    ];

    public function __invoke(): SubsonicResponse
    {
        return SubsonicResponse::ok(['openSubsonicExtensions' => self::EXTENSIONS]);
    }
}
