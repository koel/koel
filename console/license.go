package console

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/enums"
	"app/models"
	"app/services"
	"app/services/license"
)

type ActivateLicense struct{}

func (*ActivateLicense) Name() string        { return "koel:license:activate" }
func (*ActivateLicense) Description() string { return "Activate a Koel Plus license" }

func (*ActivateLicense) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "key", Description: "The license key to activate", Required: true}}
}

func (*ActivateLicense) Run(ctx context.Context, c *console.Console) error {
	c.Info("Activating license…")

	activated, err := services.From(ctx).License.Activate(ctx, c.Args[0])
	if err != nil {
		c.Error(err.Error())

		return console.Exit(1)
	}

	c.Success("Koel Plus activated! All Plus features are now available.")

	showLicense(ctx, c, activated)

	return nil
}

type DeactivateLicense struct{}

func (*DeactivateLicense) Name() string { return "koel:license:deactivate" }

func (*DeactivateLicense) Description() string {
	return "Deactivate the currently active Koel Plus license"
}

func (*DeactivateLicense) Run(ctx context.Context, c *console.Console) error {
	status, err := services.From(ctx).License.Status(ctx)
	if err != nil {
		return err
	}

	if status.License == nil {
		c.Warn("No active Plus license found.")

		return nil
	}

	confirmed, err := c.Confirm(ctx, "Are you sure you want to deactivate your Koel Plus license?", false)
	if err != nil {
		return err
	}

	if !confirmed {
		c.Warn("License deactivation aborted.")

		return nil
	}

	c.Info("Deactivating your license…")

	if err := services.From(ctx).License.Deactivate(ctx, *status.License); err != nil {
		c.Errorf("Failed to deactivate Koel Plus: %s", err)

		return console.Exit(1)
	}

	c.Info("Koel Plus has been deactivated. Plus features are now disabled.")

	return nil
}

type CheckLicenseStatus struct{}

func (*CheckLicenseStatus) Name() string        { return "koel:license:status" }
func (*CheckLicenseStatus) Description() string { return "Check the current Koel Plus license status" }

func (*CheckLicenseStatus) Run(ctx context.Context, c *console.Console) error {
	c.Info("Checking your Koel Plus license status…")

	count, err := license.Count(ctx)
	if err != nil {
		return err
	}

	if count > 1 {
		c.Warn("Multiple licenses found. This can cause unexpected behaviors.")
	}

	status, err := license.FreshStatusOf(ctx, services.From(ctx).License)
	if err != nil {
		slog.ErrorContext(ctx, "The license status can't be read.", "error", err)
		c.Error(err.Error())

		return nil
	}

	switch status.Kind {
	case enums.LicenseValid:
		c.Success("You have a valid Koel Plus license. All Plus features are enabled.")
		if status.License != nil {
			showLicense(ctx, c, *status.License)
		}
	case enums.NoLicense:
		c.Info("No license found. You can purchase one at https://koel.dev#plus")
	case enums.LicenseInvalid:
		c.Error("Your license is invalid. Plus features will not be available.")
	default:
		c.Warn("Your license status is unknown. Please try again later.")
	}

	return nil
}

func showLicense(ctx context.Context, c *console.Console, shown models.License) {
	details := license.DetailsOf(ctx, shown)

	if details.ShortKey != nil {
		c.Linef("License Key: %s", *details.ShortKey)
	}

	if details.CustomerName != nil && details.CustomerEmail != nil {
		c.Linef("Registered To: %s <%s>", *details.CustomerName, *details.CustomerEmail)
	}

	c.Line("Expires On: Never ever")
}
