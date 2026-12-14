<?php

use App\Services\ErrorReporting\ErrorReportScrubber;

return [
    'max_request_body_size' => 'never',
    'before_send' => [ErrorReportScrubber::class, 'scrub'],
];
