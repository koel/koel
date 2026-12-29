<?php

namespace App\Services;

use App\Helpers\Encoding\Bom;
use App\Helpers\Encoding\TagFixer;
use Illuminate\Support\Facades\File;
use Throwable;

class SimpleLrcReader
{
    public function tryReadForMediaFile(string $mediaFilePath): string
    {
        $lrcFilePath = self::getLrcFilePath($mediaFilePath);

        try {
            return $lrcFilePath ? trim(self::toUtf8(File::get($lrcFilePath))) : '';
        } catch (Throwable) {
            return '';
        }
    }

    private static function toUtf8(string $contents): string
    {
        $contents = (string) Bom::strip($contents);

        // TagFixer also undoes double mojibake, which a file read as is can't have.
        return mb_check_encoding($contents, 'UTF-8') ? $contents : TagFixer::fix($contents);
    }

    private static function getLrcFilePath(string $mediaFilePath): ?string
    {
        foreach (['.lrc', '.LRC'] as $extension) {
            $lrcFilePath = preg_replace('/\.[^.]+$/', $extension, $mediaFilePath);

            if (File::isFile($lrcFilePath) && File::isReadable($lrcFilePath)) {
                return $lrcFilePath;
            }
        }

        return null;
    }
}
