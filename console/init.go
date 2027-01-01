package console

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/process"

	koelconfig "app/config"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/services/users"
	"app/support"
)

const (
	docsURL        = "https://docs.koel.dev"
	appKeyVariable = "APP_KEY"
	sponsorURL     = "https://github.com/users/phanan/sponsorship"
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

	isPHPKoelDatabase, err := repositories.IsPHPKoelDatabase(ctx)
	if err != nil {
		return reportFailedInstallation(c, err)
	}

	if isPHPKoelDatabase {
		c.Error("The database is still PHP Koel's. Run `./koel koel:migrate-go` first.")

		return console.Exit(1)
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
	if err := errors.Join(err, file.Close()); err != nil {
		return true, err
	}

	return true, support.SetEnvVariables(envPath(ctx), databaseVariablesOfProcess())
}

// databaseVariablesOfProcess are saved to a new .env, so later commands use the same database.
func databaseVariablesOfProcess() []support.EnvVariable {
	values := map[string]string{"DB_CONNECTION": os.Getenv("DB_CONNECTION")}
	for _, name := range koelconfig.ConnectionVariables {
		values[name] = os.Getenv(name)
	}

	process := config.NewEnv(values)

	var variables []support.EnvVariable
	for _, name := range koelconfig.ConnectionVariables {
		if _, ok := process.Lookup(name); ok {
			variables = append(variables, support.EnvVariable{Name: name, Value: os.Getenv(name)})
		}
	}

	connection, _ := process.Lookup("DB_CONNECTION")
	if connection == "" && len(variables) > 0 {
		connection = koelconfig.MySQLConnection
	}

	if connection == "" {
		return nil
	}

	return append([]support.EnvVariable{{Name: "DB_CONNECTION", Value: connection}}, variables...)
}

// prepareEnvironment names the variables it changed in .env. This process and its environment still have the old
// values.
func prepareEnvironment(ctx context.Context, c *console.Console) ([]string, error) {
	if file := sqliteFile(ctx); file != "" {
		if err := createSQLiteFile(ctx, file); err != nil {
			return nil, err
		}
	}

	clearCaches(ctx, c)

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

func clearCaches(ctx context.Context, c *console.Console) {
	if err := cache.Flush(ctx); err != nil {
		c.Step("No cache to clear -- skipping")
	} else {
		c.Step("Cleared caches")
	}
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

func migrateDatabase(ctx context.Context, c *console.Console) error {
	_, err := c.Spin("Migrating database", func() (any, error) {
		return nil, runKoel(ctx, nil, "migrate", "--force")
	})

	return err
}

func envPath(ctx context.Context) string {
	return filepath.Join(config.From(ctx).App.BasePath, ".env")
}

func (command *Init) install(ctx context.Context, c *console.Console) (bool, error) {
	if err := migrateDatabase(ctx, c); err != nil {
		return false, err
	}

	if err := reportSQLiteFile(ctx, c); err != nil {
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

func reportSQLiteFile(ctx context.Context, c *console.Console) error {
	file := sqliteFile(ctx)
	if file == "" {
		return nil
	}

	path, err := absoluteSQLitePath(ctx, file)
	if err != nil {
		return err
	}
	c.Stepf("Using the SQLite database at %s", path)

	return nil
}

// setUpDatabase tries each connection in a new process that reads .env again, and adds the variables it changed.
func setUpDatabase(ctx context.Context, c *console.Console, changed []string) ([]string, error) {
	if sqliteFile(ctx) != "" {
		return changed, runKoel(ctx, changed, "migrate:status")
	}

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
		{Value: koelconfig.SQLiteConnection, Label: "SQLite"},
		{Value: "mysql", Label: "MySQL"},
		{Value: "mariadb", Label: "MariaDB"},
		{Value: "pgsql", Label: "PostgreSQL"},
	}, console.Default("mysql"))
	if err != nil {
		return nil, err
	}

	settings := []support.EnvVariable{{Name: "DB_CONNECTION", Value: connection}}

	if connection == koelconfig.SQLiteConnection {
		path, err := c.Ask(ctx, "Path to the DB file",
			console.Default(koelconfig.DefaultSQLiteFile),
			console.Validate(func(path string) error { return prepareSQLiteFolder(ctx, path) }),
		)
		if err != nil {
			return nil, err
		}

		if err := createSQLiteFile(ctx, path); err != nil {
			return nil, err
		}

		return append(settings,
			support.EnvVariable{Name: "DB_DATABASE", Value: path},
			support.EnvVariable{Name: "DB_HOST"},
			support.EnvVariable{Name: "DB_PORT"},
			support.EnvVariable{Name: "DB_USERNAME"},
			support.EnvVariable{Name: "DB_PASSWORD"},
		), nil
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
	if configured != "" && !library.IsReadableDirectory(configured) {
		c.Warnf("The path %s does not exist or not readable. Skipping.", configured)
		configured = ""
	}

	path, err := c.Ask(ctx, "The absolute path to your media directory",
		console.Hint("You can leave it blank and set it later via the web interface."),
		console.Default(configured),
		console.Validate(func(path string) error {
			if path != "" && !library.IsReadableDirectory(path) {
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

	if isFirstInstall || app.Env == "local" {
		c.Infof("Start Koel with `%s serve` and `%[1]s queue:work`, then open %s", executable, app.URL)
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
