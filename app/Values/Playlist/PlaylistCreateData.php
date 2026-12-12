<?php

namespace App\Values\Playlist;

use App\Enums\SmartPlaylistLimitUnit;
use App\Enums\SmartPlaylistOrder;
use App\Exceptions\PlaylistBothSongsAndRulesProvidedException;
use App\Values\SmartPlaylist\SmartPlaylistRuleGroupCollection;
use App\Values\SmartPlaylist\SmartPlaylistSelection;
use Illuminate\Contracts\Support\Arrayable;

final readonly class PlaylistCreateData implements Arrayable
{
    /**
     * @param array<string> $playableIds
     */
    private function __construct(
        public string $name,
        public string $description,
        public ?string $folderId,
        public ?string $folderName,
        public ?string $cover,
        public array $playableIds,
        public ?SmartPlaylistRuleGroupCollection $ruleGroups,
        public ?SmartPlaylistSelection $selection,
    ) {
        throw_if($this->ruleGroups && $this->playableIds, PlaylistBothSongsAndRulesProvidedException::class);
    }

    public static function make(
        string $name,
        string $description = '',
        ?string $folderId = null,
        ?string $folderName = null,
        ?string $cover = null,
        array $playableIds = [],
        ?SmartPlaylistRuleGroupCollection $ruleGroups = null,
        ?SmartPlaylistSelection $selection = null,
    ): self {
        return new self(
            name: $name,
            description: $description,
            folderId: $folderId,
            folderName: $folderName,
            cover: $cover,
            playableIds: $playableIds,
            ruleGroups: $ruleGroups,
            selection: $selection,
        );
    }

    /** @return array{smart_limit: ?int, smart_limit_unit: ?SmartPlaylistLimitUnit, smart_order: ?SmartPlaylistOrder} */
    public function smartPlaylistSelectionAttributes(): array
    {
        $selection = $this->ruleGroups ? $this->selection : null;

        return ($selection ?? SmartPlaylistSelection::make())->toPlaylistAttributes();
    }

    /** @inheritdoc */
    public function toArray(): array
    {
        return [
            'name' => $this->name,
            'description' => $this->description,
            'folder_id' => $this->folderId,
            'cover' => $this->cover,
            'playable_ids' => $this->playableIds,
            'rule_groups' => $this->ruleGroups,
            'selection' => $this->selection,
        ];
    }
}
