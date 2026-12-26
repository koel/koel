<?php

declare(strict_types=1);

namespace Tests\Feature\KoelPlus\Ai;

use App\Ai\AiAssistantResult;
use App\Ai\AiRequestContext;
use App\Ai\Tools\CreateSmartPlaylist;
use App\Models\Playlist;
use Laravel\Ai\Tools\Request;
use PHPUnit\Framework\Attributes\Test;
use Tests\PlusTestCase;

use function Tests\create_user;

class CreateSmartPlaylistToolTest extends PlusTestCase
{
    #[Test]
    public function createsFavoriteRuleFromStringValue(): void
    {
        $result = new AiAssistantResult();

        app()->instance(AiAssistantResult::class, $result);
        app()->instance(AiRequestContext::class, new AiRequestContext(create_user()));

        app()
            ->make(CreateSmartPlaylist::class)
            ->handle(new Request([
                'name' => 'Not Loved',
                'rule_groups' => [
                    ['rules' => [['model' => 'favorite', 'operator' => 'is', 'value' => ['false']]]],
                ],
            ]));

        /** @var Playlist $playlist */
        $playlist = $result->data['playlist'];

        self::assertSame([false], $playlist->rule_groups->first()->rules->first()->value);
    }
}
