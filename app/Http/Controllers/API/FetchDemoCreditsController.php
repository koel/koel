<?php

namespace App\Http\Controllers\API;

use App\Http\Controllers\Controller;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Facades\File;
use Throwable;

class FetchDemoCreditsController extends Controller
{
    public function __invoke(): JsonResponse
    {
        try {
            return response()->json(json_decode(File::get(resource_path('demo-credits.json')), true));
        } catch (Throwable) {
            return response()->json();
        }
    }
}
