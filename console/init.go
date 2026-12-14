package console

import (
	"context"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/process"

	"app/models"
	"app/services"
	"app/services/images"
	"app/services/library"
	"app/services/users"
	"app/support"
)

const (
	docsURL        = "https://docs.koel.dev"
	appKeyVariable = "APP_KEY"
	sponsorURL     = "https://github.com/users/phanan/sponsorship"
	placeholderURL = "https://your.koel.host"
)

var (
	errDatabaseUnreachable = errors.New("cannot connect to the database")
	errAppKeyHidden        = errors.New("the environment sets an empty APP_KEY, which hides the one in .env; remove it")
)

// Init installs or upgrades Koel.
type Init struct {
	withoutScheduler bool
}

func (*Init) Name() string        { return "koel:init" }
func (*Init) Description() string { return "Install or upgrade Koel" }

func (command *Init) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&command.withoutScheduler, "no-scheduler", false, "Do not install scheduler")
	flags.Bool("no-assets", false, "Accepted for existing install scripts; Koel comes with its front-end assets")
}

func (command *Init) Run(ctx context.Context, c *console.Console) error {
	c.Line("KOEL INSTALLATION WIZARD")
	c.Infof("Remember, you can always install/upgrade manually using the guide at %s", docsURL)

	isNewEnv, err := createEnvFile(ctx)
	if err != nil {
		return reportFailedInstallation(c, err)
	}

	if isNewEnv {
		c.Step("Created .env")

		return services.From(ctx).RunAgain(ctx, nil)
	}

	changed, err := prepareEnvironment(ctx, c)
	if err != nil {
		return reportFailedInstallation(c, err)
	}

	if len(changed) > 0 {
		return services.From(ctx).RunAgain(ctx, changed)
	}

	isFirstInstall, err := command.install(ctx, c)
	if err != nil {
		return reportFailedInstallation(c, err)
	}

	return reportInstallation(ctx, c, isFirstInstall)
}

// createEnvFile returns false when there's a .env already. A new one is for its owner only, as it will hold secrets.
func createEnvFile(ctx context.Context) (bool, error) {
	file, err := os.OpenFile(envPath(ctx), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	_, err = file.Write(services.From(ctx).ExampleEnv)

	return true, errors.Join(err, file.Close())
}

// prepareEnvironment names the variables it changed in .env. This process and its environment still have the old
// values.
func prepareEnvironment(ctx context.Context, c *console.Console) ([]string, error) {
	if err := cache.Flush(ctx); err != nil {
		c.Step("No cache to clear -- skipping")
	} else {
		c.Step("Cleared caches")
	}

	var changed []string
	if config.From(ctx).App.Key == "" {
		if err := generateAppKey(ctx); err != nil {
			return nil, err
		}
		c.Step("Generated app key")
		changed = append(changed, appKeyVariable)
	}

	return setUpDatabase(ctx, c, changed)
}

// generateAppKey never replaces a key in .env, which existing data is encrypted with.
func generateAppKey(ctx context.Context) error {
	stored, err := support.ReadEnvVariable(envPath(ctx), appKeyVariable)
	if err != nil {
		return err
	}

	if stored != "" {
		return errAppKeyHidden
	}

	return runKoel(ctx, nil, "key:generate")
}

func envPath(ctx context.Context) string {
	return filepath.Join(config.From(ctx).App.BasePath, ".env")
}

func (command *Init) install(ctx context.Context, c *console.Console) (bool, error) {
	_, err := c.Spin("Migrating database", func() (any, error) {
		return nil, runKoel(ctx, nil, "migrate", "--force")
	})
	if err != nil {
		return false, err
	}

	hasUsers, err := model.Query[models.User]().Exists(ctx)
	if err != nil {
		return false, err
	}

	if !hasUsers {
		if _, err := users.GetOrCreateFirstAdmin(ctx); err != nil {
			return false, err
		}
		c.Step("Created default admin account")
	}

	moveLegacyFiles(ctx, c)

	if err := setMediaPath(ctx, c); err != nil {
		return false, err
	}

	if runtime.GOOS != "windows" && !command.withoutScheduler {
		if _, err := installScheduler(ctx); err != nil {
			c.Warnf("Failed to install scheduler. Please install manually: %s/cli-commands#command-scheduling", docsURL)
		}
	}

	_, err = announceBuild(ctx)

	return !hasUsers, err
}

// moveLegacyFiles cleans up after old versions of Koel. What it can't move is no reason to stop the upgrade.
func moveLegacyFiles(ctx context.Context, c *console.Console) {
	count, err := images.MoveLegacyImages(ctx)
	if err != nil {
		c.Warnf("Some images in public/img/storage could not be moved and stay there: %s", err)
	} else if count > 0 {
		c.Step(fmt.Sprintf("Moved %d legacy image(s)", count))
	}

	if err := removeLegacyManifests(ctx); err != nil {
		c.Warnf("The old web app manifests could not be removed: %s", err)
	}
}

// removeLegacyManifests removes the files that old versions came with, unless someone edited them.
func removeLegacyManifests(ctx context.Context) error {
	for _, name := range []string{"manifest.json", "manifest-remote.json"} {
		path := filepath.Join(config.From(ctx).App.BasePath, "public", name)

		contents, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return err
		}

		var manifest struct {
			StartURL string `json:"start_url"`
		}
		if json.Unmarshal(contents, &manifest) != nil || !strings.HasPrefix(manifest.StartURL, placeholderURL) {
			continue
		}

		if err := os.Remove(path); err != nil {
			return err
		}
	}

	return nil
}

// setUpDatabase tries each connection in a new process that reads .env again, and adds the variables it changed.
func setUpDatabase(ctx context.Context, c *console.Console, changed []string) ([]string, error) {
	for runKoel(ctx, changed, "migrate:status") != nil {
		c.Warn("Cannot connect to the database.")

		wantsSetup, err := c.Confirm(ctx, "Do you want to set it up now?", false)
		if err != nil {
			return nil, err
		}

		if !wantsSetup {
			return nil, errDatabaseUnreachable
		}

		settings, err := askForDatabaseSettings(ctx, c)
		if err != nil {
			return nil, err
		}

		if err := support.SetEnvVariables(envPath(ctx), settings); err != nil {
			return nil, err
		}

		for _, setting := range settings {
			changed = append(changed, setting.Name)
		}
	}

	return changed, nil
}

func askForDatabaseSettings(ctx context.Context, c *console.Console) ([]support.EnvVariable, error) {
	connection, err := c.Select(ctx, "Your DB driver of choice", []console.Item[string]{
		{Value: "mysql", Label: "MySQL"},
		{Value: "mariadb", Label: "MariaDB"},
		{Value: "pgsql", Label: "PostgreSQL"},
		{Value: "sqlite-persistent", Label: "SQLite"},
	}, console.Default("mysql"))
	if err != nil {
		return nil, err
	}

	settings := []support.EnvVariable{{Name: "DB_CONNECTION", Value: connection}}

	if connection == "sqlite-persistent" {
		path, err := c.Ask(ctx, "Absolute path to the DB file", console.Required())

		return append(settings,
			support.EnvVariable{Name: "DB_DATABASE", Value: path},
			support.EnvVariable{Name: "DB_HOST"},
			support.EnvVariable{Name: "DB_PORT"},
			support.EnvVariable{Name: "DB_USERNAME"},
			support.EnvVariable{Name: "DB_PASSWORD"},
		), err
	}

	for _, setting := range []struct{ name, question, fallback string }{
		{"DB_HOST", "DB host", "127.0.0.1"},
		{"DB_PORT", "DB port (leave empty for default)", ""},
		{"DB_DATABASE", "DB name", "koel"},
		{"DB_USERNAME", "DB user", "koel"},
	} {
		value, err := c.Ask(ctx, setting.question, console.Default(setting.fallback))
		if err != nil {
			return nil, err
		}
		settings = append(settings, support.EnvVariable{Name: setting.name, Value: value})
	}

	password, err := c.Secret(ctx, "DB password", console.Default(""))

	return append(settings, support.EnvVariable{Name: "DB_PASSWORD", Value: password}), err
}

func setMediaPath(ctx context.Context, c *console.Console) error {
	current, err := library.MediaPath(ctx)
	if current != "" || err != nil {
		return err
	}

	configured := services.From(ctx).Koel.MediaPath
	if configured != "" && !isReadableDirectory(configured) {
		c.Warnf("The path %s does not exist or not readable. Skipping.", configured)
		configured = ""
	}

	path, err := c.Ask(ctx, "The absolute path to your media directory",
		console.Hint("You can leave it blank and set it later via the web interface."),
		console.Default(configured),
		console.Validate(func(path string) error {
			if path != "" && !isReadableDirectory(path) {
				return errors.New("the path does not exist or is not readable")
			}

			return nil
		}),
	)
	if path == "" || err != nil {
		return err
	}

	_, err = library.UpdateMediaPath(ctx, path)

	return err
}

func isReadableDirectory(path string) bool {
	_, err := os.ReadDir(path)

	return err == nil
}

func reportFailedInstallation(c *console.Console, err error) error {
	c.Errorf("Oops! Koel installation or upgrade didn't finish successfully: %s", err)
	c.Errorf("For further troubleshooting, visit %s/troubleshooting.", docsURL)

	return console.Exit(1)
}

func reportInstallation(ctx context.Context, c *console.Console, isFirstInstall bool) error {
	app := config.From(ctx).App
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	c.Success("All done!")

	if app.Env == "local" {
		c.Infof("Koel can now be run from localhost with `%s serve`", executable)
	} else {
		c.Infof("A shiny Koel is now available at %s", app.URL)
	}

	if isFirstInstall {
		c.Infof("Log in with email %s and password %s", users.FirstAdminEmail, users.FirstAdminPassword)
	}

	c.Infof("Documentation can be found at %s", docsURL)
	c.Infof("Consider supporting Koel’s development: %s", sponsorURL)
	c.Info("Finally, thanks for using Koel. You rock!")

	return nil
}

func runKoel(ctx context.Context, withoutVariables []string, arguments ...string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	runner := process.Timeout(0)
	for _, name := range withoutVariables {
		runner = runner.UnsetEnv(name)
	}

	result, err := runner.Run(ctx, executable, arguments...)
	if err != nil {
		return err
	}

	if result.Failed() {
		return fmt.Errorf("`koel %s` failed: %s", arguments[0], result.ErrorOutput)
	}

	return nil
}
