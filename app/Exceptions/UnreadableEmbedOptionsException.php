<?php

namespace App\Exceptions;

use Illuminate\Contracts\Debug\ShouldntReport;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Response;
use RuntimeException;

class UnreadableEmbedOptionsException extends RuntimeException implements ShouldntReport
{
    public static function create(): self
    {
        return new self('The embed options could not be read.');
    }

    public function render(): JsonResponse
    {
        return response()->json(['message' => 'Not found.'], Response::HTTP_NOT_FOUND);
    }
}
