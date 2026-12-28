<?php

namespace App\Policies;

use App\Models\Tag;
use App\Models\User;

class TagPolicy
{
    public function own(User $user, Tag $tag): bool
    {
        return $tag->ownedBy($user);
    }
}
