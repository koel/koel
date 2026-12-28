<?php

namespace App\Http\Requests\API\Tag;

use App\Http\Requests\API\Request;
use Illuminate\Validation\Rule;

/**
 * @property-read string $name
 */
class TagUpdateRequest extends Request
{
    /** @inheritdoc */
    public function rules(): array
    {
        return [
            'name' => [Rule::required(), Rule::string()->max(255)],
        ];
    }
}
