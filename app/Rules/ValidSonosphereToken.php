<?php

namespace App\Rules;

use App\Services\Integrations\SonosphereService;
use Closure;
use Illuminate\Contracts\Validation\ValidationRule;

class ValidSonosphereToken implements ValidationRule
{
    /** @param string $value */
    public function validate(string $attribute, mixed $value, Closure $fail): void
    {
        if (!app(SonosphereService::class)->validateToken($value)) {
            $fail('Invalid Sonosphere token.');
        }
    }
}
