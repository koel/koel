<?php

declare(strict_types=1);

namespace Tests\Unit\Services;

use App\Services\SimpleLrcReader;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Str;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\test_path;

class SimpleLrcReaderTest extends TestCase
{
    private SimpleLrcReader $reader;

    public function setUp(): void
    {
        parent::setUp();

        $this->reader = new SimpleLrcReader();
    }

    #[Test]
    public function tryReadForMediaFile(): void
    {
        $base = sys_get_temp_dir() . '/' . Str::uuid();
        $lrcFile = $base . '.lrc';

        File::copy(test_path('fixtures/simple.lrc'), $lrcFile);

        self::assertSame("Line 1\nLine 2\nLine 3", $this->reader->tryReadForMediaFile($base . '.mp3'));
        File::delete($lrcFile);
    }

    /** @return array<string, array{string, string}> */
    public static function provideLrcContents(): array
    {
        $spaced = "[00:01.00]Hello\u{A0}\u{A0}my love\n[00:02.00]Goodbye\u{A0}\u{A0}my love";
        $western = "[00:01.00]Garçon à la fenêtre\n[00:02.00]Où vas-tu ?";
        $chinese = "[00:01.00]月亮代表我的心\n[00:02.00]你问我爱你有多深";

        return [
            'UTF-8' => [$spaced, $spaced],
            'UTF-8 with BOM' => ["\xEF\xBB\xBF" . $western, $western],
            'UTF-16LE with BOM' => ["\xFF\xFE" . mb_convert_encoding($chinese, 'UTF-16LE', 'UTF-8'), $chinese],
            'GB2312' => [mb_convert_encoding($chinese, 'GB18030', 'UTF-8'), $chinese],
            'Windows-1252' => [mb_convert_encoding($western, 'Windows-1252', 'UTF-8'), $western],
        ];
    }

    #[Test]
    #[DataProvider('provideLrcContents')]
    public function tryReadForMediaFileReturnsUtf8(string $contents, string $expected): void
    {
        $base = sys_get_temp_dir() . '/' . Str::uuid();
        $lrcFile = $base . '.lrc';

        File::put($lrcFile, $contents);

        self::assertSame($expected, $this->reader->tryReadForMediaFile($base . '.mp3'));
        File::delete($lrcFile);
    }
}
