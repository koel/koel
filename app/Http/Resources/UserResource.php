<?php

namespace App\Http\Resources;

use App\Enums\Acl\Role;
use App\Models\User;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

class UserResource extends JsonResource
{
    public const array JSON_STRUCTURE = [
        'type',
        'id',
        'name',
        'email',
        'avatar',
        'preferences',
        'is_prospect',
        'sso_provider',
        'sso_id',
        'is_admin',
        'role',
        'abilities',
        'subsonic_api_key',
        'two_factor',
        'has_password',
        'permissions' => [
            'edit',
            'delete',
        ],
    ];

    public function __construct(
        private readonly User $user,
    ) {
        parent::__construct($user);
    }

    /** @inheritdoc */
    public function toArray(Request $request): array
    {
        $currentUser = $request->user();
        $isCurrentUser = $this->user->is($currentUser);

        return [
            'type' => 'users',
            'id' => $this->user->public_id,
            'name' => $this->user->name,
            'email' => $this->user->email,
            'avatar' => $this->user->avatar,
            'preferences' => $this->when($isCurrentUser, fn () => $this->user->preferences),
            'is_prospect' => $this->user->is_prospect,
            'sso_provider' => $this->user->sso_provider,
            'sso_id' => $this->user->sso_id,
            'is_admin' => $this->user->role === Role::ADMIN, // @todo remove this backward-compatibility field
            'role' => $this->user->role,
            'abilities' => $this->when($isCurrentUser, fn () => $this->user
                ->getPermissionsViaRoles()
                ->pluck('name')
                ->toArray()),
            'subsonic_api_key' => $this->when($isCurrentUser, fn () => $this->user->subsonic_api_key),
            'two_factor' => $this->when($isCurrentUser, fn (): bool => $this->user->hasTwoFactorEnabled()),
            'has_password' => $this->when($isCurrentUser, fn (): bool => (bool) $this->user->password),
            'permissions' => [
                'edit' => $currentUser->can('update', $this->user),
                'delete' => $currentUser->can('destroy', $this->user),
            ],
        ];
    }
}
