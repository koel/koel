// Package sso logs users in through Google, OpenID Connect, or a reverse proxy that vouches for them.
package sso

import (
	"context"
	"net/http"
	"net/mail"
	"net/netip"

	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	koelconfig "app/config"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/license"
)

const (
	Google        = "Google"
	OpenIDConnect = "OpenID Connect"
	ReverseProxy  = "Reverse Proxy"

	defaultOrganizationSlug = "koel"
)

// User is someone a provider vouches for.
type User struct {
	Provider string
	ID       string
	Email    string
	Name     string
	Avatar   *string
}

// UserOfProfile returns nil for a profile without an email address the provider verified: only such an address
// links an existing account.
func UserOfProfile(profile social.Profile, provider string) *User {
	email := profile.VerifiedEmail()
	if email == "" {
		return nil
	}

	user := User{Provider: provider, ID: profile.ID, Email: email, Name: profile.Name}
	if user.Name == "" {
		user.Name = email
	}

	if profile.Avatar != "" {
		user.Avatar = &profile.Avatar
	}

	return &user
}

// UserOfProxyHeaders returns nil when the user header is missing.
func UserOfProxyHeaders(header http.Header, config koelconfig.SSO) *User {
	identifier := header.Get(config.ProxyAuthUserHeader)
	if identifier == "" {
		return nil
	}

	email := identifier + "@reverse.proxy"
	if address, err := mail.ParseAddress(identifier); err == nil && address.Address == identifier {
		email = identifier
	}

	name := header.Get(config.ProxyAuthPreferredNameHeader)
	if name == "" {
		name = identifier
	}

	return &User{Provider: ReverseProxy, ID: identifier, Email: email, Name: name}
}

// ProxyAuthenticatedUser is the user an allowed proxy names, created or updated, or nil when the request didn't
// come from an allowed proxy or names no one. The proxy is the peer itself, so remoteAddress is the connection's,
// not the client address trusted proxies forward.
func ProxyAuthenticatedUser(ctx context.Context, remoteAddress string, header http.Header) (*models.User, error) {
	config := services.From(ctx).SSO

	peer, err := netip.ParseAddrPort(remoteAddress)
	if err != nil || !isAllowed(peer.Addr().Unmap(), config.ProxyAuthAllowedAddresses) {
		return nil, nil
	}

	ssoUser := UserOfProxyHeaders(header, config)
	if ssoUser == nil {
		return nil, nil
	}

	user, err := CreateOrUpdateUser(ctx, *ssoUser, config.DefaultRole())

	return &user, err
}

func isAllowed(address netip.Addr, allowList []string) bool {
	for _, entry := range allowList {
		if prefix, err := netip.ParsePrefix(entry); err == nil && prefix.Contains(address) {
			return true
		}

		if allowed, err := netip.ParseAddr(entry); err == nil && allowed.Unmap() == address {
			return true
		}
	}

	return false
}

// CreateOrUpdateUser links the provider's account to the user with it or with its email address, or creates a user
// with the default role in the default organization.
func CreateOrUpdateUser(ctx context.Context, ssoUser User, defaultRole enums.Role) (models.User, error) {
	existing, err := repositories.FindUserBySSO(ctx, ssoUser.Provider, ssoUser.ID, ssoUser.Email)
	if err != nil {
		return models.User{}, err
	}

	if existing != nil {
		return *existing, linkAccount(ctx, existing, ssoUser)
	}

	plus, err := services.IsPlus(ctx)
	if err != nil {
		return models.User{}, err
	}

	if !defaultRole.IsAvailable(plus) {
		return models.User{}, license.ErrPlusRequired
	}

	organization, _, err := model.FirstOrCreate[models.Organization](ctx,
		map[string]any{"slug": defaultOrganizationSlug},
		map[string]any{"name": "Koel"},
	)
	if err != nil {
		return models.User{}, err
	}

	user := models.User{
		Name:           ssoUser.Name,
		Email:          ssoUser.Email,
		AvatarFile:     ssoUser.Avatar,
		SSOID:          &ssoUser.ID,
		SSOProvider:    &ssoUser.Provider,
		OrganizationID: organization.ID,
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		if _, err := model.Query[models.Organization]().
			WhereEq("id", organization.ID).
			WhereNull("owner_id").
			Update(ctx, map[string]any{"owner_id": user.ID}); err != nil {
			return models.User{}, err
		}

		return user, SyncRole(ctx, user, defaultRole)
	})
}

func SyncRole(ctx context.Context, user models.User, role enums.Role) error {
	stored, err := repositories.GetRoleByName(ctx, role)
	if err != nil {
		return err
	}

	_, err = model.Sync(ctx, &user, "roles", []int64{stored.ID})

	return err
}

// linkAccount accepts the invitation of a user who hadn't, and keeps a custom avatar over the provider's.
func linkAccount(ctx context.Context, user *models.User, ssoUser User) error {
	changes := map[string]any{"sso_id": ssoUser.ID, "sso_provider": ssoUser.Provider}

	if user.IsProspect() {
		changes["name"] = ssoUser.Name
		changes["invitation_token"] = nil
		changes["invitation_accepted_at"] = date.Now(ctx)
	}

	if user.AvatarFile == nil || *user.AvatarFile == "" {
		changes["avatar"] = ssoUser.Avatar
	}

	return model.Update(ctx, user, changes)
}
