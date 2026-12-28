<?php

namespace App\Http\Requests\API\Tag\Concerns;

use App\Enums\TaggableType;
use Illuminate\Validation\Rule;

/**
 * @property-read string $type
 * @property-read array<string> $ids
 */
trait ValidatesTaggables
{
    /** @return array<string, array<mixed>> */
    private static function taggableRules(): array
    {
        return [
            'type' => [Rule::required(), Rule::enum(TaggableType::class)],
            'ids' => [Rule::required(), Rule::array(), 'min:1'],
            'ids.*' => [Rule::string()],
        ];
    }

    public function taggableType(): TaggableType
    {
        return TaggableType::from($this->type);
    }
}
