<?php

namespace App\Values;

use App\Models\Album;
use App\Models\Artist;
use App\Models\Song;
use Illuminate\Support\Collection;

final readonly class TaggedItems
{
    /**
     * @param Collection<int, Song> $songs
     * @param Collection<int, Album> $albums
     * @param Collection<int, Artist> $artists
     */
    private function __construct(
        public Collection $songs,
        public Collection $albums,
        public Collection $artists,
    ) {}

    /**
     * @param Collection<int, Song> $songs
     * @param Collection<int, Album> $albums
     * @param Collection<int, Artist> $artists
     */
    public static function make(Collection $songs, Collection $albums, Collection $artists): self
    {
        return new self($songs, $albums, $artists);
    }
}
