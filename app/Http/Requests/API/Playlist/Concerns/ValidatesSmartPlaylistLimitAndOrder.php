<?php

namespace App\Http\Requests\API\Playlist\Concerns;

use App\Enums\SmartPlaylistLimitUnit;
use App\Enums\SmartPlaylistOrder;
use App\Values\SmartPlaylist\SmartPlaylistLimit;
use App\Values\SmartPlaylist\SmartPlaylistSelection;
use Illuminate\Support\Arr;
use Illuminate\Validation\Rule;

trait ValidatesSmartPlaylistLimitAndOrder
{
    /** @return array<string, array<mixed>> */
    private function smartPlaylistLimitAndOrderRules(): array
    {
        return [
            'limit' => [Rule::sometimes(), Rule::nullable(), Rule::array()],
            'limit.value' => ['required_with:limit', Rule::numeric()->integer()->min(1)->max(100_000)],
            'limit.unit' => ['required_with:limit', Rule::enum(SmartPlaylistLimitUnit::class)],
            'order' => [Rule::sometimes(), Rule::nullable(), Rule::enum(SmartPlaylistOrder::class)],
        ];
    }

    private function smartPlaylistSelection(): SmartPlaylistSelection
    {
        return SmartPlaylistSelection::make(
            limit: $this->limit
                ? SmartPlaylistLimit::make(
                    (int) Arr::get($this->limit, 'value'),
                    SmartPlaylistLimitUnit::from(Arr::get($this->limit, 'unit')),
                )
                : null,
            order: $this->order ? SmartPlaylistOrder::from($this->order) : null,
        );
    }
}
