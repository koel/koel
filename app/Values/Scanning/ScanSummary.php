<?php

namespace App\Values\Scanning;

use Carbon\CarbonInterface;

final readonly class ScanSummary
{
    private function __construct(
        public string $scanId,
        public int $successCount,
        public int $skippedCount,
        public int $errorCount,
        public CarbonInterface $startedAt,
    ) {}

    public static function make(
        string $scanId,
        int $successCount,
        int $skippedCount,
        int $errorCount,
        ?CarbonInterface $startedAt = null,
    ): self {
        return new self($scanId, $successCount, $skippedCount, $errorCount, $startedAt ?? now());
    }

    public function hasValidFiles(): bool
    {
        return ($this->successCount + $this->skippedCount) > 0;
    }
}
