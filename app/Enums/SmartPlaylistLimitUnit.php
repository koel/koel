<?php

namespace App\Enums;

enum SmartPlaylistLimitUnit: string
{
    case SONGS = 'songs';
    case MINUTES = 'minutes';
    case HOURS = 'hours';

    public function toSeconds(int $value): ?int
    {
        return match ($this) {
            self::SONGS => null,
            self::MINUTES => $value * 60,
            self::HOURS => $value * 3600,
        };
    }
}
