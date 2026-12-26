<?php

namespace App\Listeners;

use App\Services\LibraryManager;
use App\Services\MediaBrowser;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Queue\Attributes\DebounceFor;

#[DebounceFor(10, maxWait: 60)]
readonly class PruneLibrary implements ShouldQueue
{
    public function __construct(
        private LibraryManager $libraryManager,
        private MediaBrowser $mediaBrowser,
    ) {}

    public function handle(): void
    {
        $this->libraryManager->prune();
        $this->mediaBrowser->deleteEmptyFolders();
    }
}
