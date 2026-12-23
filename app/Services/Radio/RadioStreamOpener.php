<?php

namespace App\Services\Radio;

class RadioStreamOpener
{
    /**
     * @param resource $context
     *
     * @return resource|false
     */
    public function open(string $url, mixed $context): mixed
    {
        set_error_handler(static fn (): bool => true);

        try {
            return fopen($url, 'r', false, $context);
        } finally {
            restore_error_handler();
        }
    }
}
