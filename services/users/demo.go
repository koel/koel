package users

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"time"

	"github.com/x-way/crawlerdetect"
	"go.laravel.com/cache"
	"go.laravel.com/config"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/support"
)

const (
	DemoPassword     = "demo"
	crawlerDemoEmail = "demo@koel.dev"

	demoCreationLockTime = 10 * time.Second
)

// FindOrCreateDemoUser gives crawlers one account to share, and everyone else one for their IP address.
func FindOrCreateDemoUser(ctx context.Context, ip, userAgent string) (models.User, error) {
	email := crawlerDemoEmail
	if !crawlerdetect.IsCrawler(userAgent) {
		digest := sha1.Sum([]byte(config.From(ctx).App.Key + ip))
		email = hex.EncodeToString(digest[:])[:8] + "@" + demoUserDomain
	}

	var user models.User
	err := cache.Lock(support.CacheKey("create demo user", email), demoCreationLockTime).
		BlockRun(ctx, demoCreationLockTime, func(ctx context.Context) error {
			existing, err := repositories.FindUserByEmail(ctx, email)
			if existing != nil {
				user = *existing
			}
			if existing != nil || err != nil {
				return err
			}

			organization, err := DefaultOrganization(ctx)
			if err != nil {
				return err
			}

			user, err = Create(ctx, NewUser{Name: "Koel", Email: email, Password: DemoPassword, Role: enums.RoleUser}, organization.ID)

			return err
		})

	return user, err
}
