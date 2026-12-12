<?php

namespace App\Values\SmartPlaylist;

use App\Enums\SmartPlaylistLimitUnit;
use App\Enums\SmartPlaylistOrder;

/**
 * How many of a smart playlist's matching songs to keep, and in which order to pick and list them.
 */
final readonly class SmartPlaylistSelection
{
    private function __construct(
        public ?SmartPlaylistLimit $limit,
        public ?SmartPlaylistOrder $order,
    ) {}

    public static function make(?SmartPlaylistLimit $limit = null, ?SmartPlaylistOrder $order = null): self
    {
        return new self($limit, $order);
    }

    /** @return array{smart_limit: ?int, smart_limit_unit: ?SmartPlaylistLimitUnit, smart_order: ?SmartPlaylistOrder} */
    public function toPlaylistAttributes(): array
    {
        return [
            'smart_limit' => $this->limit?->value,
            'smart_limit_unit' => $this->limit?->unit,
            'smart_order' => $this->order,
        ];
    }
}
