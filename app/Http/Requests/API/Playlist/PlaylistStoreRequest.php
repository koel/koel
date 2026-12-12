<?php

namespace App\Http\Requests\API\Playlist;

use App\Http\Requests\API\Playlist\Concerns\ValidatesPlaylistFolder;
use App\Http\Requests\API\Playlist\Concerns\ValidatesSmartPlaylistLimitAndOrder;
use App\Http\Requests\API\Request;
use App\Rules\AllPlayablesAreAccessibleBy;
use App\Rules\ValidImageData;
use App\Rules\ValidSmartPlaylistRulePayload;
use App\Values\Playlist\PlaylistCreateData;
use App\Values\SmartPlaylist\SmartPlaylistRuleGroupCollection;
use Illuminate\Support\Arr;
use Illuminate\Validation\Rule;

/**
 * @property array<string> $songs
 * @property-read ?string $folder_id
 * @property-read ?string $folder_name
 * @property-read ?string $description
 * @property-read array $rules
 * @property-read ?array{value: int|string, unit: string} $limit
 * @property-read ?string $order
 * @property-read string $name
 * @property-read ?string $cover
 */
class PlaylistStoreRequest extends Request
{
    use ValidatesPlaylistFolder;
    use ValidatesSmartPlaylistLimitAndOrder;

    /** @inheritdoc */
    public function rules(): array
    {
        return [
            'name' => [Rule::required()],
            'songs' => [Rule::array(), new AllPlayablesAreAccessibleBy($this->user())],
            'description' => [Rule::string(), Rule::sometimes(), Rule::nullable()], // backward compatibility for mobile apps
            'rules' => [Rule::array(), Rule::nullable(), new ValidSmartPlaylistRulePayload()],
            ...$this->playlistFolderRules(),
            ...$this->smartPlaylistLimitAndOrderRules(),
            'cover' => [Rule::sometimes(), Rule::nullable(), new ValidImageData()],
        ];
    }

    public function toDto(): PlaylistCreateData
    {
        return PlaylistCreateData::make(
            name: $this->name,
            description: (string) $this->description,
            folderId: $this->folder_id,
            folderName: $this->folder_name,
            cover: $this->cover,
            playableIds: Arr::wrap($this->songs),
            ruleGroups: $this->rules ? SmartPlaylistRuleGroupCollection::create(Arr::wrap($this->rules)) : null,
            selection: $this->smartPlaylistSelection(),
        );
    }
}
