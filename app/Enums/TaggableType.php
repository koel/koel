<?php

namespace App\Enums;

enum TaggableType: string
{
    case PLAYABLE = 'playable';
    case ALBUM = 'album';
    case ARTIST = 'artist';
    case PODCAST = 'podcast';
    case RADIO_STATION = 'radio-station';

    public function relationName(): string
    {
        return match ($this) {
            self::PLAYABLE => 'songs',
            self::ALBUM => 'albums',
            self::ARTIST => 'artists',
            self::PODCAST => 'podcasts',
            self::RADIO_STATION => 'radioStations',
        };
    }
}
