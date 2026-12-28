<?php

namespace App\Enums;

enum TaggableType: string
{
    case PLAYABLE = 'playable';
    case ALBUM = 'album';
    case ARTIST = 'artist';

    public function relationName(): string
    {
        return match ($this) {
            self::PLAYABLE => 'songs',
            self::ALBUM => 'albums',
            self::ARTIST => 'artists',
        };
    }
}
