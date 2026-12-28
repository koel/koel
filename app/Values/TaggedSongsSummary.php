<?php

namespace App\Values;

final readonly class TaggedSongsSummary
{
    private function __construct(
        public int $songCount,
        public float $length,
    ) {}

    public static function make(int $songCount, float $length): self
    {
        return new self(songCount: $songCount, length: $length);
    }
}
