<?php

namespace App\Services\ErrorReporting;

use Sentry\Breadcrumb;
use Sentry\Event;
use Sentry\EventHint;
use Sentry\ExceptionDataBag;

/**
 * Strip what could identify a user or grant access from an error report before it leaves the server:
 * the request itself (URL, query string, headers), the query strings of outgoing HTTP calls,
 * and values that look like passwords, tokens, or keys in messages.
 */
final class ErrorReportScrubber
{
    private const string SECRET_PATTERN = '/(["\']?)\b(\w*(?:password|passwd|pwd|token|api[_-]?key|secret))\b\1(\s*[=:]\s*)("[^"\\\\]*+(?:\\\\.[^"\\\\]*+)*+"|\'[^\'\\\\]*+(?:\\\\.[^\'\\\\]*+)*+\'|[^\s&,;)]++)/i';

    private const string URL_QUERY_PATTERN = '~(\bhttps?://[^\s?#"\'<>]+)\?[^\s#"\'<>]+~i';

    public static function scrub(Event $event, ?EventHint $hint = null): Event
    {
        $event->setRequest([]);

        $event->setExceptions(array_map(
            static fn (ExceptionDataBag $exception): ExceptionDataBag => $exception->setValue(
                self::redact($exception->getValue()),
            ),
            $event->getExceptions(),
        ));

        $event->setBreadcrumb(array_map(self::scrubBreadcrumb(...), $event->getBreadcrumbs()));

        $message = $event->getMessage();

        if ($message !== null) {
            $event->setMessage(self::redact($message), $event->getMessageParams());
        }

        return $event;
    }

    public static function redact(string $text): string
    {
        $withoutUrlQueries = preg_replace(self::URL_QUERY_PATTERN, '$1?[Filtered]', $text);

        if ($withoutUrlQueries === null) {
            return '[Filtered]';
        }

        return preg_replace(self::SECRET_PATTERN, '$1$2$1$3[Filtered]', $withoutUrlQueries) ?? '[Filtered]';
    }

    private static function scrubBreadcrumb(Breadcrumb $breadcrumb): Breadcrumb
    {
        $breadcrumb = $breadcrumb->withoutMetadata('http.query');
        $message = $breadcrumb->getMessage();

        return $message === null ? $breadcrumb : $breadcrumb->withMessage(self::redact($message));
    }
}
