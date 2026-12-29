<?php

declare(strict_types=1);

namespace Tests\Unit\Helpers\Encoding;

use App\Helpers\Encoding\TagFixer;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

class TagFixerTest extends TestCase
{
    #[Test]
    public function recoversGb18030FromRawBytes(): void
    {
        $bytes = mb_convert_encoding('你好世界', 'GB18030', 'UTF-8');

        self::assertSame('你好世界', TagFixer::fix($bytes));
    }

    #[Test]
    public function recoversGb18030FromDoubleMojibake(): void
    {
        // Simulate getID3's failure mode: raw GB2312 bytes treated as Latin-1, then
        // converted to UTF-8. The result is valid UTF-8 but renders as nonsense
        // ("安妮" → "°²ÄÝ"). The fixer must round-trip through Latin-1 to recover.
        $rawBytes = mb_convert_encoding('安妮', 'GB18030', 'UTF-8');
        $doubleMojibake = mb_convert_encoding($rawBytes, 'UTF-8', 'ISO-8859-1');

        self::assertSame('安妮', TagFixer::fix($doubleMojibake));
    }

    #[Test]
    public function recoversLatin1FromRawBytes(): void
    {
        $bytes = mb_convert_encoding('Café déjà vu', 'Windows-1252', 'UTF-8');

        self::assertSame('Café déjà vu', TagFixer::fix($bytes));
    }

    #[Test]
    public function passesThroughValidUtf8(): void
    {
        self::assertSame('Café', TagFixer::fix('Café'));
        self::assertSame('東京', TagFixer::fix('東京'));
        self::assertSame('Привет', TagFixer::fix('Привет'));
    }

    #[Test]
    public function leavesIsolatedHighBytesAloneOnTheCjkPath(): void
    {
        // Real UTF-8 strings whose Latin-1 form has isolated high bytes (e.g. "Cafés"
        // → bytes 43 61 66 E9 73) must NOT trigger CJK conversion, even though E9 73
        // is structurally a valid GB18030 sequence. The all-high-bytes-paired heuristic
        // protects against this.
        self::assertSame('Cafés', TagFixer::fix('Cafés'));
        self::assertSame('Renée Smith', TagFixer::fix('Renée Smith'));
    }

    /** @return array<string, array{string}> */
    public static function provideLatinTextWithPairedAccents(): array
    {
        return [
            'Finnish' => ['Väärään aikaan'],
            'Estonian' => ['Jäääär'],
            'Portuguese' => ['De Coração pra Coração'],
            'German' => ['Süße Grüße'],
            'capitals' => ['DE CORAÇÃO PRA CORAÇÃO'],
            'French quotation marks' => ["Motet «\u{A0}Jesu, meine Freude\u{A0}»"],
        ];
    }

    #[Test]
    #[DataProvider('provideLatinTextWithPairedAccents')]
    public function leavesLatinTextWithPairedAccentsAlone(string $text): void
    {
        self::assertSame($text, TagFixer::fix($text));
    }

    #[Test]
    public function recoversLatin1WithPairedAccentsFromRawBytes(): void
    {
        $bytes = mb_convert_encoding('Väärään aikaan', 'Windows-1252', 'UTF-8');

        self::assertSame('Väärään aikaan', TagFixer::fix($bytes));
    }

    /** @return array<string, array{string}> */
    public static function provideChineseTextResemblingLatinWords(): array
    {
        return [
            'only accented lowercase letters' => ['忐忑'],
            'accented capitals after a word in capitals' => ['HAYA乐团'],
            'irregular casing before a capitalized word' => ['音乐殿堂MusicPalace'],
            'accented lowercase letters before a lowercase word' => ['忐忑remix'],
            'bytes of a Windows-1252 apostrophe between Latin letters' => ['A掗cho, a掗cho'],
        ];
    }

    #[Test]
    #[DataProvider('provideChineseTextResemblingLatinWords')]
    public function recoversGb18030ResemblingLatinWords(string $text): void
    {
        $bytes = mb_convert_encoding($text, 'GB18030', 'UTF-8');

        self::assertSame($text, TagFixer::fix($bytes));
        self::assertSame($text, TagFixer::fix(mb_convert_encoding($bytes, 'UTF-8', 'ISO-8859-1')));
    }

    #[Test]
    public function passesThroughEmptyAndNonString(): void
    {
        self::assertSame('', TagFixer::fix(''));
        self::assertNull(TagFixer::fix(null));
        self::assertSame(42, TagFixer::fix(42));
    }
}
