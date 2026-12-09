<?php

namespace App\Http\Requests\API;

use App\Rules\ValidSonosphereToken;
use Illuminate\Validation\Rule;

/**
 * @property string $token
 */
class SetSonosphereTokenRequest extends Request
{
    /** @inheritdoc */
    public function rules(): array
    {
        return ['token' => [Rule::bail(), Rule::required(), Rule::string(), new ValidSonosphereToken()]];
    }
}
