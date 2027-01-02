<?php

namespace App\Models;

use App\Builders\UserBuilder;
use App\Casts\UserPreferencesCast;
use App\Enums\Acl\Role as RoleEnum;
use App\Models\Concerns\Users\HasUserAttributes;
use App\Models\Concerns\Users\HasUserRelationships;
use App\Observers\UserObserver;
use App\Values\User\UserPreferences;
use Carbon\Carbon;
use Database\Factories\UserFactory;
use Illuminate\Database\Eloquent\Attributes\Appends;
use Illuminate\Database\Eloquent\Attributes\Guarded;
use Illuminate\Database\Eloquent\Attributes\Hidden;
use Illuminate\Database\Eloquent\Attributes\ObservedBy;
use Illuminate\Database\Eloquent\Attributes\UseEloquentBuilder;
use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Prunable;
use Illuminate\Foundation\Auth\User as Authenticatable;
use Illuminate\Notifications\Notifiable;
use Illuminate\Support\Collection as BaseCollection;
use Laravel\Passkeys\Contracts\PasskeyUser;
use Laravel\Passkeys\PasskeyAuthenticatable;
use Laravel\Sanctum\HasApiTokens;
use Laravel\Sanctum\PersonalAccessToken;
use OwenIt\Auditing\Auditable;
use OwenIt\Auditing\Contracts\Auditable as AuditableContract;
use Spatie\Permission\Traits\HasRoles;

/**
 * @property ?Carbon $deletion_requested_at
 * @property ?Carbon $invitation_accepted_at
 * @property ?Carbon $invited_at
 * @property ?Carbon $two_factor_confirmed_at
 * @property ?User $invitedBy
 * @property ?array<int, string> $two_factor_recovery_codes
 * @property ?string $invitation_token
 * @property ?string $subsonic_api_key
 * @property ?string $subsonic_api_key_hash
 * @property ?string $two_factor_secret
 * @property Collection<array-key, Playlist> $collaboratedPlaylists
 * @property Collection<array-key, Playlist> $playlists
 * @property Collection<array-key, PlaylistFolder> $playlistFolders
 * @property Collection<array-key, Tag> $tags
 * @property Collection<array-key, Podcast> $podcasts
 * @property Collection<array-key, Theme> $themes
 * @property Organization $organization
 * @property PersonalAccessToken $currentAccessToken
 * @property UserPreferences $preferences
 * @property int $id
 * @property string $email
 * @property string $name
 * @property string $organization_id
 * @property ?string $password
 * @property string $public_id
 * @property-read ?string $sso_id
 * @property-read ?string $sso_provider
 * @property-read bool $connected_to_lastfm Whether the user is connected to Last.fm
 * @property-read bool $has_custom_avatar
 * @property-read bool $is_prospect
 * @property-read bool $can_set_password_without_current_one
 * @property-read string $avatar
 * @property-read RoleEnum $role
 *
 * @method static UserFactory factory(...$parameters)
 */
#[ObservedBy(UserObserver::class)]
#[UseEloquentBuilder(UserBuilder::class)]
#[Guarded([
    'id',
    'public_id',
    'subsonic_api_key',
    'subsonic_api_key_hash',
    'two_factor_secret',
    'two_factor_recovery_codes',
    'two_factor_confirmed_at',
])]
#[Hidden([
    'password',
    'remember_token',
    'subsonic_api_key',
    'subsonic_api_key_hash',
    'two_factor_secret',
    'two_factor_recovery_codes',
    'two_factor_confirmed_at',
    'created_at',
    'updated_at',
    'invitation_accepted_at',
])]
#[Appends(['avatar'])]
class User extends Authenticatable implements AuditableContract, PasskeyUser
{
    use Auditable;
    use HasApiTokens;
    use HasFactory;
    use HasRoles {
        scopeRole as scopeWhereRole;
    }
    use HasUserAttributes;
    use HasUserRelationships;
    use Notifiable;
    use PasskeyAuthenticatable;
    use Prunable;

    public const string FIRST_ADMIN_NAME = 'Koel';
    public const string FIRST_ADMIN_EMAIL = 'admin@koel.dev';
    public const string FIRST_ADMIN_PASSWORD = 'KoelIsCool';
    public const string DEMO_PASSWORD = 'demo';
    public const string DEMO_USER_DOMAIN = 'demo.koel.dev';
    public const int INVITATION_LIFETIME_DAYS = 7;

    protected array $auditExclude = ['password', 'remember_token', 'invitation_token'];
    protected $with = ['roles', 'permissions'];

    protected function casts(): array
    {
        return [
            'password' => 'hashed',
            'preferences' => UserPreferencesCast::class,
            'subsonic_api_key' => 'encrypted',
            'two_factor_secret' => 'encrypted',
            'two_factor_recovery_codes' => 'encrypted:array',
            'two_factor_confirmed_at' => 'datetime',
            'deletion_requested_at' => 'datetime',
        ];
    }

    public function hasTwoFactorEnabled(): bool
    {
        return (bool) $this->two_factor_confirmed_at;
    }

    public function isPendingDeletion(): bool
    {
        return (bool) $this->deletion_requested_at;
    }

    // @mago-ignore lint:no-redundant-method-override
    public static function query(): UserBuilder
    {
        /** @var UserBuilder */
        return parent::query();
    }

    public function getRouteKeyName(): string
    {
        return 'public_id';
    }

    public function prunable(): Builder
    {
        return static::query()
            ->where(static function (Builder $query): void {
                self::whereInvitationExpired($query);

                if (config('koel.misc.demo')) {
                    $query->orWhere(static function (Builder $demoQuery): void {
                        self::whereDemoAccountIsInactive($demoQuery);
                    });
                }
            });
    }

    private static function whereInvitationExpired(Builder $query): void
    {
        $query->whereNotNull('invitation_token')->where(
            'invited_at',
            '<',
            now()->subDays(self::INVITATION_LIFETIME_DAYS),
        );
    }

    private static function whereDemoAccountIsInactive(Builder $query): void
    {
        $query
            ->where('created_at', '<=', now()->subWeek())
            ->where('email', 'like', '%@' . self::DEMO_USER_DOMAIN)
            ->whereDoesntHave('interactions', static function (Builder $query): void {
                $query->where('last_played_at', '>=', now()->subDays(7));
            });
    }

    public function isGuest(): bool
    {
        return $this->role === RoleEnum::GUEST;
    }

    public function shouldIncludePublicMedia(): bool
    {
        return $this->isGuest() || $this->preferences->includePublicMedia;
    }

    public function subscribedToPodcast(Podcast $podcast): bool
    {
        return $this->podcasts()->whereKey($podcast)->exists();
    }

    /** @return BaseCollection<RoleEnum> */
    public function getAssignableRoles(): BaseCollection
    {
        if (!$this->can('manage', self::class)) {
            return collect();
        }

        return RoleEnum::allAvailable()
            ->filter(fn (RoleEnum $role) => $this->role->canManage($role))
            ->sortBy(static fn (RoleEnum $role): int => $role->level())
            ->values();
    }
}
