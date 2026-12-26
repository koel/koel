<?php

declare(strict_types=1);

namespace Tests\Feature;

use App\Http\Resources\UserProspectResource;
use App\Mail\UserInvite;
use App\Models\Organization;
use App\Models\User;
use Illuminate\Support\Facades\Mail;
use Illuminate\Support\Str;
use PHPUnit\Framework\Attributes\Test;
use Tests\TestCase;

use function Tests\create_admin;
use function Tests\create_manager;

class UserInvitationTest extends TestCase
{
    #[Test]
    public function invite(): void
    {
        Mail::fake();

        $this
            ->postAs(
                'api/invitations',
                [
                    'emails' => ['foo@bar.io', 'bar@baz.ai'],
                    'role' => 'admin',
                ],
                create_admin(),
            )
            ->assertSuccessful()
            ->assertJsonStructure([0 => UserProspectResource::JSON_STRUCTURE]);

        Mail::assertQueued(UserInvite::class, 2);
    }

    #[Test]
    public function preventRoleEscalation(): void
    {
        $this
            ->postAs(
                'api/invitations',
                [
                    'emails' => ['foo@bar.io', 'bar@baz.ai'],
                    'role' => 'admin',
                ],
                create_manager(),
            )
            ->assertUnprocessable()
            ->assertJsonValidationErrors('role');
    }

    #[Test]
    public function cannotInviteNonAvailableRole(): void
    {
        $this
            ->postAs(
                'api/invitations',
                [
                    'emails' => ['foo@bar.io', 'bar@baz.ai'],
                    'role' => 'manager',
                ],
                create_admin(),
            )
            ->assertUnprocessable()
            ->assertJsonValidationErrors('role');
    }

    #[Test]
    public function nonAdminCannotInvite(): void
    {
        Mail::fake();

        $this->postAs('api/invitations', [
            'emails' => ['foo@bar.io', 'bar@baz.ai'],
            'role' => 'user',
        ])->assertForbidden();

        Mail::assertNothingQueued();
    }

    #[Test]
    public function getProspect(): void
    {
        $prospect = self::createProspect();

        $this
            ->get("api/invitations?token=$prospect->invitation_token")
            ->assertSuccessful()
            ->assertJsonStructure(UserProspectResource::JSON_STRUCTURE);
    }

    #[Test]
    public function refuseAnInvitationOlderThanAWeek(): void
    {
        $prospect = self::createProspect();
        $prospect->update(['invited_at' => now()->subDays(8)]);

        $this->get("api/invitations?token=$prospect->invitation_token")->assertNotFound();

        $this->post('api/invitations/accept', [
            'token' => $prospect->invitation_token,
            'name' => 'Bruce Dickinson',
            'password' => 'SuperSecretPassword',
        ])->assertNotFound();

        self::assertTrue($prospect->refresh()->is_prospect);
    }

    #[Test]
    public function revoke(): void
    {
        $prospect = self::createProspect();

        $this->deleteAs('api/invitations', ['email' => $prospect->email], create_admin())->assertSuccessful();

        $this->assertModelMissing($prospect);
    }

    #[Test]
    public function nonAdminCannotRevoke(): void
    {
        $prospect = self::createProspect();

        $this->deleteAs('api/invitations', ['email' => $prospect->email])->assertForbidden();

        $this->assertModelExists($prospect);
    }

    #[Test]
    public function cannotRevokeInvitationOfAnotherOrganization(): void
    {
        $prospect = User::factory()->prospect()->for(Organization::factory()->createOne())->createOne();

        $this->deleteAs('api/invitations', ['email' => $prospect->email], create_admin())->assertUnprocessable();

        $this->assertModelExists($prospect);
    }

    #[Test]
    public function accept(): void
    {
        $prospect = self::createProspect();

        $this
            ->post('api/invitations/accept', [
                'token' => $prospect->invitation_token,
                'name' => 'Bruce Dickinson',
                'password' => 'SuperSecretPassword',
            ])
            ->assertSuccessful()
            ->assertJsonStructure(['token', 'audio-token']);

        $prospect->refresh();

        self::assertFalse($prospect->is_prospect);
    }

    private static function createProspect(): User
    {
        return User::factory()->for(create_admin(), 'invitedBy')->createOne([
            'invitation_token' => Str::uuid()->toString(),
            'invited_at' => now(),
        ]);
    }
}
