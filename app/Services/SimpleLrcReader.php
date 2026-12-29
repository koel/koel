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

        if (mb_check_encoding($contents, 'UTF-8')) {
            return $contents;
        }

        // TagFixer also undoes double mojibake, which a file read as is can't have.
        return self::isLatinWithApostrophes($contents)
            ? mb_convert_encoding($contents, 'UTF-8', 'Windows-1252')
            : TagFixer::fix($contents);
    }

    /**
     * In a text file, a Windows-1252 apostrophe between letters (L’écho) is far likelier than a GB18030 character with
     * the same two bytes. Without the apostrophes, Latin text has its accented letters apart or inside words.
     */
    private static function isLatinWithApostrophes(string $contents): bool
    {
        $letter = '[A-Za-z\xC0-\xD6\xD8-\xF6\xF8-\xFF]';
        $plain = (string) preg_replace("/(?<=$letter)\\x92(?=$letter)/", "'", $contents);

        return (
            (!preg_match('/[\x80-\xFF]{2}/', $plain) || TagFixer::readsAsLatinText($plain))
            && mb_check_encoding($contents, 'Windows-1252')
        );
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
