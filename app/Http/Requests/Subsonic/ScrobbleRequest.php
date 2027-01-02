<?php

namespace App\Http\Requests\Subsonic;

use App\Http\Requests\Request;
use Carbon\CarbonInterface;
use Illuminate\Support\Arr;
use Illuminate\Validation\Rule;

/**
 * @property list<string> $id
 * @property bool $submission
 * @property list<string> $time
 */
class ScrobbleRequest extends Request
{
    protected function prepareForValidation(): void
    {
        $this->merge([
            'id' => array_values(Arr::wrap($this->input('id'))),
            'time' => array_values(Arr::wrap($this->input('time'))),
            'submission' => filter_var($this->input('submission', true), FILTER_VALIDATE_BOOL),
        ]);
    }

    /** @inheritdoc */
    public function rules(): array
    {
        return [
            'id' => [Rule::required(), Rule::array(), 'min:1'],
            'id.*' => [Rule::string()],
            'time' => [Rule::array()],
            'time.*' => [Rule::numeric()->integer()],
        ];
    }

    public function getPlayedAt(int $songIndex): CarbonInterface
    {
        $milliseconds = $this->time[$songIndex] ?? Arr::first($this->time);

        return $milliseconds === null ? now() : now()->setTimestamp(intdiv((int) $milliseconds, 1000));
    }
}
