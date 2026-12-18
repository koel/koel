// Package invitations invites people to an organization by email, and lets them in.
package invitations

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/enums"
	"app/mails"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/users"
	"app/support"
)

var ErrNotFound error = &web.Error{Status: http.StatusNotFound, Message: "The invitation token is invalid."}

// Invite creates a prospect in the inviter's organization for each address and mails them an invitation.
func Invite(ctx context.Context, emails []string, role enums.Role, inviter models.User) ([]models.User, error) {
	prospects := make([]models.User, 0, len(emails))

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, email := range distinctAddresses(emails) {
			prospect := models.User{
				Email:           email,
				OrganizationID:  inviter.OrganizationID,
				InvitedByID:     &inviter.ID,
				InvitationToken: new(str.UUID()),
				InvitedAt:       new(date.Now(ctx)),
			}
			if err := users.CreateMember(ctx, &prospect, role); err != nil {
				return err
			}

			if err := sendInvitation(ctx, prospect, inviter); err != nil {
				return err
			}
			prospects = append(prospects, prospect)
		}

		return nil
	})

	return prospects, err
}

func distinctAddresses(emails []string) []string {
	var distinct []string
	for _, email := range emails {
		isSame := func(other string) bool { return strings.EqualFold(other, email) }
		if !slices.ContainsFunc(distinct, isSame) {
			distinct = append(distinct, email)
		}
	}

	return distinct
}

func sendInvitation(ctx context.Context, prospect, inviter models.User) error {
	branded, err := mails.BrandedFor(ctx, prospect)
	if err != nil {
		return err
	}

	link, err := services.MailLink[Link](ctx, "invitation/accept/"+*prospect.InvitationToken, prospect)
	if err != nil {
		return err
	}

	return mail.To(prospect.MailAddress()).Queue(ctx, mails.UserInvite{
		Branded:     branded,
		InviterName: inviter.Name,
		URL:         link,
	})
}

// Link changes the link in an invitation, which starts as the path of the page that accepts it.
type Link func(ctx context.Context, link string, invitee models.User) (string, error)

// Links are Koel's own: client-url.
func Links() support.NamedList[Link] {
	return support.NamedList[Link]{{Name: "client-url", Value: services.ClientLink}}
}

// FindProspect gives ErrNotFound for an unknown or expired invitation.
func FindProspect(ctx context.Context, token string) (models.User, error) {
	prospect, err := repositories.FindProspectByToken(ctx, token, date.Now(ctx).Add(-users.InvitationLifetime))
	if err != nil {
		return models.User{}, err
	}

	if prospect == nil || prospect.IsPendingDeletion() {
		return models.User{}, ErrNotFound
	}

	return *prospect, nil
}

// Accept makes the prospect a user. Only one of two requests with the same invitation gets in.
func Accept(ctx context.Context, token, name, password string) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	prospect, err := FindProspect(ctx, token)
	if err != nil {
		return models.User{}, err
	}

	accepted, err := model.Query[models.User]().
		WhereEq("id", prospect.ID).
		WhereEq("invitation_token", token).
		Update(ctx, db.Values{
			"name":                   name,
			"password":               hashed,
			"invitation_token":       nil,
			"invitation_accepted_at": date.Now(ctx),
		})
	if err != nil {
		return models.User{}, err
	}

	if accepted == 0 {
		return models.User{}, ErrNotFound
	}

	return model.Find[models.User](ctx, prospect.ID)
}

// FindProspectInOrganizationOf finds someone invited to the user's organization who hasn't accepted yet.
func FindProspectInOrganizationOf(ctx context.Context, user models.User, email string) (models.User, error) {
	prospect, err := repositories.FindUserByEmail(ctx, email)
	if err != nil {
		return models.User{}, err
	}

	if prospect == nil || !prospect.IsProspect() || prospect.OrganizationID != user.OrganizationID {
		return models.User{}, ErrNotFound
	}

	return *prospect, nil
}
