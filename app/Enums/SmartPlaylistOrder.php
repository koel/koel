<?php

namespace App\Enums;

enum SmartPlaylistOrder: string
{
    case RANDOM = 'random';
    case MOST_PLAYED = 'most_played';
    case LEAST_PLAYED = 'least_played';
    case RECENTLY_ADDED = 'recently_added';
    case RECENTLY_PLAYED = 'recently_played';
    case LEAST_RECENTLY_PLAYED = 'least_recently_played';
    case HIGHEST_RATED = 'highest_rated';
    case TITLE = 'title';
}
