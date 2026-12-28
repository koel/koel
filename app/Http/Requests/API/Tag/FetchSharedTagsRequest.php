<?php

namespace App\Http\Requests\API\Tag;

use App\Http\Requests\API\Request;
use App\Http\Requests\API\Tag\Concerns\ValidatesTaggables;

class FetchSharedTagsRequest extends Request
{
    use ValidatesTaggables;

    /** @inheritdoc */
    public function rules(): array
    {
        return self::taggableRules();
    }
}
