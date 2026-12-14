<?php

namespace App\Exceptions;

use RuntimeException;

class MediaFolderUnavailableException extends RuntimeException
{
    public static function create(string $mediaPath): self
    {
        return new self(sprintf(
            'The media folder "%s" is missing or empty, while the library still has songs in it. Is its drive mounted?',
            $mediaPath,
        ));
    }
}
