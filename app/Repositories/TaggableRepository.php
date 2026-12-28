<?php

namespace App\Repositories;

use App\Enums\TaggableType;
use App\Models\Album;
use App\Models\Artist;
use App\Models\Song;
use Illuminate\Database\Eloquent\Collection;

class TaggableRepository
{
    /**
     * @param array<string> $ids
     *
     * @return Collection<int, Song>|Collection<int, Album>|Collection<int, Artist>
     */
    public function getMany(TaggableType $type, array $ids): Collection
    {
        return match ($type) {
            TaggableType::PLAYABLE => Song::query()->whereNull('songs.podcast_id')->findMany($ids),
            TaggableType::ALBUM => Album::query()->findMany($ids),
            TaggableType::ARTIST => Artist::query()->findMany($ids),
        };
    }
}
