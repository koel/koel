<?php

namespace App\Exceptions;

use RuntimeException;

final class TicketmasterBusyException extends RuntimeException
{
    public static function create(): self
    {
        return new self('No Ticketmaster call is allowed right now.');
    }
}
