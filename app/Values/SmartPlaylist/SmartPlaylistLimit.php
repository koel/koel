<?php

namespace App\Values\SmartPlaylist;

use App\Enums\SmartPlaylistLimitUnit;
use Illuminate\Contracts\Support\Arrayable;

final readonly class SmartPlaylistLimit implements Arrayable
{
    private function __construct(
        public int $value,
        public SmartPlaylistLimitUnit $unit,
    ) {}

    public static function make(int $value, SmartPlaylistLimitUnit $unit): self
    {
        return new self($value, $unit);
    }

    public function toSeconds(): ?int
    {
        return $this->unit->toSeconds($this->value);
    }

    /** @return array{value: int, unit: string} */
    public function toArray(): array
    {
        return [
            'value' => $this->value,
            'unit' => $this->unit->value,
        ];
    }
}
