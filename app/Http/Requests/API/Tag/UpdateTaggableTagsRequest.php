<?php

namespace App\Http\Requests\API\Tag;

use App\Http\Requests\API\Request;
use App\Http\Requests\API\Tag\Concerns\ValidatesTaggables;
use Illuminate\Validation\Rule;

class UpdateTaggableTagsRequest extends Request
{
    use ValidatesTaggables;

    /** @inheritdoc */
    public function rules(): array
    {
        return [
            ...self::taggableRules(),
            'add' => [Rule::sometimes(), Rule::array()],
            'add.*' => [Rule::string()->max(255)],
            'remove' => [Rule::sometimes(), Rule::array()],
            'remove.*' => [Rule::string()],
        ];
    }

    /** @return array<string> */
    public function addedNames(): array
    {
        return $this->validated('add', []);
    }

    /** @return array<string> */
    public function removedNames(): array
    {
        return $this->validated('remove', []);
    }
}
