package console

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/storage"
	"golang.org/x/oauth2"

	koelconfig "app/config"
	"app/enums"
	"app/services"
	"app/services/library"
	"app/services/remotedisk"
	"app/services/songstorage"
	"app/services/users"
	"app/support"
)

const storageDriverVariable = "STORAGE_DRIVER"

// SetUpStorage asks where song files should go, and sets that storage up.
type SetUpStorage struct{}

func (*SetUpStorage) Name() string        { return "koel:storage" }
func (*SetUpStorage) Description() string { return "Set up and configure Koel’s storage" }

func (*SetUpStorage) Run(ctx context.Context, c *console.Console) error {
	current := services.From(ctx).Koel.StorageDriver

	c.Info("This command will set up and configure Koel’s storage.")
	c.Info("Current storage configuration:")
	c.Linef("Driver: %s", current.DriverName())

	if current == enums.LocalStorage {
		mediaPath, err := library.MediaPath(ctx)
		if err != nil {
			return err
		}

		if mediaPath == "" {
			mediaPath = "<not set>"
		}
		c.Linef("Media path: %s", mediaPath)
	}

	setUp, err := askForStorage(ctx, c, current)
	if err != nil {
		return err
	}

	if err := setUp(ctx, c); err != nil {
		return err
	}
	c.Success("Storage has been set up.")

	return nil
}

func askForStorage(ctx context.Context, c *console.Console, current enums.SongStorageType) (func(context.Context, *console.Console) error, error) {
	isPlus, err := services.IsPlus(ctx)
	if !isPlus || err != nil {
		return setUpLocalStorage, err
	}

	storage, err := c.Select(ctx, "Where do you want to store your media files?", []console.Item[enums.SongStorageType]{
		{Value: enums.LocalStorage, Label: "This server"},
		{Value: enums.S3Storage, Label: "Amazon S3 or compatible services (DO Spaces, Cloudflare R2, etc.)"},
		{Value: enums.DropboxStorage, Label: "Dropbox"},
		{Value: enums.WebDAVStorage, Label: "WebDAV (NextCloud, ownCloud, etc.)"},
	}, console.Default(current))

	switch storage {
	case enums.S3Storage:
		return setUpS3Storage, err
	case enums.DropboxStorage:
		return setUpDropboxStorage, err
	case enums.WebDAVStorage:
		return setUpWebDAVStorage, err
	default:
		return setUpLocalStorage, err
	}
}

type SetUpLocalStorage struct{}

func (*SetUpLocalStorage) Name() string        { return "koel:storage:local" }
func (*SetUpLocalStorage) Description() string { return "Set up the local storage for Koel" }

func (*SetUpLocalStorage) Run(ctx context.Context, c *console.Console) error {
	return setUpLocalStorage(ctx, c)
}

type SetUpS3Storage struct{}

func (*SetUpS3Storage) Name() string { return "koel:storage:s3" }

func (*SetUpS3Storage) Description() string {
	return "Set up Amazon S3 or a compatible service as the storage driver for Koel"
}

func (*SetUpS3Storage) Run(ctx context.Context, c *console.Console) error {
	return setUpS3Storage(ctx, c)
}

type SetUpDropboxStorage struct{}

func (*SetUpDropboxStorage) Name() string { return "koel:storage:dropbox" }
func (*SetUpDropboxStorage) Description() string {
	return "Set up Dropbox as the storage driver for Koel"
}

func (*SetUpDropboxStorage) Run(ctx context.Context, c *console.Console) error {
	return setUpDropboxStorage(ctx, c)
}

type SetUpWebDAVStorage struct{}

func (*SetUpWebDAVStorage) Name() string { return "koel:storage:webdav" }

func (*SetUpWebDAVStorage) Description() string {
	return "Set up WebDAV (NextCloud, ownCloud, etc.) as the storage driver for Koel"
}

func (*SetUpWebDAVStorage) Run(ctx context.Context, c *console.Console) error {
	return setUpWebDAVStorage(ctx, c)
}

func setUpLocalStorage(ctx context.Context, c *console.Console) error {
	introduceStorageSetup(c, "Setting up local storage for Koel.")

	current, err := library.MediaPath(ctx)
	if err != nil {
		return err
	}

	mediaPath, err := c.Ask(ctx, "Enter the absolute path to your media files",
		console.Default(current),
		console.Validate(func(path string) error {
			if path == "" || !library.IsReadableDirectory(path) || tryWriting(path) != nil {
				return errors.New("the path you entered is not read- and/or writeable. Please check and try again")
			}

			return nil
		}),
	)
	if err != nil {
		return err
	}

	if mediaPath, err = library.UpdateMediaPath(ctx, mediaPath); err != nil {
		return err
	}

	driver := support.EnvVariable{Name: storageDriverVariable, Value: enums.LocalStorage.DriverName()}
	if err := support.SetEnvVariables(envPath(ctx), []support.EnvVariable{driver}); err != nil {
		return err
	}
	c.Info("Local storage has been set up.")

	wantsScan, err := c.Confirm(ctx, "Would you want to initialize a scan now?", false)
	if !wantsScan || err != nil {
		return err
	}

	owner, err := users.GetOrCreateFirstAdmin(ctx)
	if err != nil {
		return err
	}

	settings := library.ScanConfiguration{Owner: owner, MakesPublic: true, ExtractsFolderStructure: true}

	return scanLibrary(ctx, c, mediaPath, settings, max(services.From(ctx).Koel.ScanJobs, 1))
}

func setUpS3Storage(ctx context.Context, c *console.Console) error {
	if err := requirePlusForStorage(ctx, c, "S3"); err != nil {
		return err
	}
	introduceStorageSetup(c, "Setting up S3 or an S3-compatible service as the storage driver for Koel.")

	bucket, _ := config.From(ctx).Filesystems.Disks["s3"].(config.S3Disk)
	secret := bucket.Credentials.SecretAccessKey
	bucket.Credentials = config.AWSCredentials{}

	variables, err := askForSettings(ctx, c, enums.S3Storage, []storageSetting{
		{variable: "AWS_ACCESS_KEY_ID", question: "Enter the access key ID (AWS_ACCESS_KEY_ID)", value: &bucket.Credentials.AccessKeyID},
		{
			variable: "AWS_SECRET_ACCESS_KEY",
			question: "Enter the secret access key (AWS_SECRET_ACCESS_KEY)",
			value:    &bucket.Credentials.SecretAccessKey,
			current:  secret,
			isSecret: true,
		},
		{variable: "AWS_REGION", question: `Enter the region (AWS_REGION; for Cloudflare R2, use "auto")`, value: &bucket.Region},
		{variable: "AWS_ENDPOINT", question: "Enter the endpoint (AWS_ENDPOINT)", value: &bucket.Endpoint},
		{variable: "AWS_BUCKET", question: "Enter the bucket name (AWS_BUCKET)", value: &bucket.Bucket},
	})
	if err != nil {
		return err
	}

	disk, err := storage.Build(ctx, bucket)
	if err == nil {
		err = trySettings(ctx, c, remotedisk.NewS3(disk))
	}
	if err != nil {
		return reportFailedStorageSetup(c, err, "Please check your configuration and try again.")
	}

	return saveStorageSettings(ctx, c, variables)
}

// setUpDropboxStorage asks again until Dropbox lets Koel in.
func setUpDropboxStorage(ctx context.Context, c *console.Console) error {
	if err := requirePlusForStorage(ctx, c, "Dropbox"); err != nil {
		return err
	}
	introduceStorageSetup(c, "Setting up Dropbox as the storage driver for Koel.")

	transport := services.From(ctx).DiskTransport
	for {
		var settings koelconfig.Dropbox
		current := services.From(ctx).Dropbox

		variables, err := askForSettings(ctx, c, enums.DropboxStorage, []storageSetting{
			{variable: "DROPBOX_APP_KEY", question: "Enter your Dropbox app key", value: &settings.AppKey, current: current.AppKey},
			{
				variable: "DROPBOX_APP_SECRET",
				question: "Enter your Dropbox app secret",
				value:    &settings.AppSecret,
				current:  current.AppSecret,
				isSecret: true,
			},
		})
		if err != nil {
			return err
		}

		c.Linef("Visit %s/dropbox/authorize/%s to authorize Koel, then paste the access code here.",
			strings.TrimRight(config.From(ctx).App.URL, "/"), settings.AppKey)
		code, err := c.Ask(ctx, "Access code")
		if err != nil {
			return err
		}

		token, err := remotedisk.DropboxLogin(settings).
			Exchange(context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Transport: transport}), strings.TrimSpace(code))
		if refusal, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
			c.Errorf("Failed to authorize with Dropbox. The server said: %s.", refusal.ErrorDescription)
			c.Info("Please try again.")

			continue
		}
		if err != nil {
			return err
		}
		settings.RefreshToken = token.RefreshToken

		if err := trySettings(ctx, c, remotedisk.NewDropbox(settings, transport)); err != nil {
			_ = reportFailedStorageSetup(c, err, "Please make sure the app has the correct permissions and try again.")

			continue
		}

		return saveStorageSettings(ctx, c, append(variables,
			support.EnvVariable{Name: "DROPBOX_REFRESH_TOKEN", Value: settings.RefreshToken}))
	}
}

func setUpWebDAVStorage(ctx context.Context, c *console.Console) error {
	if err := requirePlusForStorage(ctx, c, "WebDAV"); err != nil {
		return err
	}
	introduceStorageSetup(c, "Setting up WebDAV as the storage driver for Koel.")

	var settings koelconfig.WebDAV
	current := services.From(ctx).WebDAV

	variables, err := askForSettings(ctx, c, enums.WebDAVStorage, []storageSetting{
		{
			variable:    "WEBDAV_BASE_URL",
			question:    "Enter your WebDAV base URL",
			placeholder: "https://your-nextcloud.example/remote.php/dav/files/<username>/",
			value:       &settings.BaseURL,
			current:     strings.TrimRight(current.BaseURL, "/"),
			normalize:   func(url string) string { return strings.TrimRight(url, "/") + "/" },
		},
		{variable: "WEBDAV_USERNAME", question: "Enter your WebDAV username", value: &settings.Username, current: current.Username},
		{
			variable: "WEBDAV_PASSWORD",
			question: "Enter your WebDAV password",
			value:    &settings.Password,
			current:  current.Password,
			isSecret: true,
		},
		{
			variable:  "WEBDAV_PATH_PREFIX",
			question:  "Optional path prefix beneath the base URL (no leading or trailing slash)",
			value:     &settings.PathPrefix,
			current:   current.PathPrefix,
			normalize: func(prefix string) string { return strings.Trim(prefix, "/") },
		},
	})
	if err != nil {
		return err
	}

	disk := remotedisk.NewWebDAV(settings, services.From(ctx).DiskTransport)
	if err := trySettings(ctx, c, disk); err != nil {
		return reportFailedStorageSetup(c, err, "Please check your configuration and run this command again.")
	}

	return saveStorageSettings(ctx, c, variables)
}

func requirePlusForStorage(ctx context.Context, c *console.Console, driver string) error {
	isPlus, err := services.IsPlus(ctx)
	if isPlus || err != nil {
		return err
	}
	c.Errorf("%s as a storage driver is only available in Koel Plus.", driver)

	return console.Exit(1)
}

func introduceStorageSetup(c *console.Console, description string) {
	c.Info(description)
	c.Warn("Changing the storage configuration can cause irreversible data loss.")
	c.Warn("Consider backing up your data before proceeding.")
}

// storageSetting is a question whose answer goes to the value, and later to the variable in .env.
type storageSetting struct {
	variable    string
	question    string
	placeholder string
	value       *string
	current     string
	isSecret    bool
	normalize   func(answer string) string
}

func (setting storageSetting) ask(ctx context.Context, c *console.Console) (string, error) {
	if !setting.isSecret {
		answer, err := c.Ask(ctx, setting.question, console.Default(setting.current), console.Placeholder(setting.placeholder))

		return strings.TrimSpace(answer), err
	}

	question := setting.question
	if setting.current != "" {
		question += " (leave blank to keep the current one)"
	}

	answer, err := c.Secret(ctx, question, console.Default(""))
	if answer == "" {
		answer = setting.current
	}

	return answer, err
}

func askForSettings(
	ctx context.Context,
	c *console.Console,
	storage enums.SongStorageType,
	settings []storageSetting,
) ([]support.EnvVariable, error) {
	variables := []support.EnvVariable{{Name: storageDriverVariable, Value: storage.DriverName()}}

	for _, setting := range settings {
		answer, err := setting.ask(ctx, c)
		if err != nil {
			return nil, err
		}

		if setting.normalize != nil {
			answer = setting.normalize(answer)
		}
		*setting.value = answer
		variables = append(variables, support.EnvVariable{Name: setting.variable, Value: answer})
	}

	return variables, nil
}

func trySettings(ctx context.Context, c *console.Console, disk remotedisk.Disk) error {
	c.Line("Uploading a test file to make sure everything is working...")

	return songstorage.TryWritingTo(ctx, disk)
}

func reportFailedStorageSetup(c *console.Console, err error, hint string) error {
	c.Errorf("Failed to upload a test file: %s.", strings.TrimRight(err.Error(), "."))
	c.Line(hint)

	return console.Exit(1)
}

func saveStorageSettings(ctx context.Context, c *console.Console, variables []support.EnvVariable) error {
	if err := support.SetEnvVariables(envPath(ctx), variables); err != nil {
		return err
	}
	c.Info("All done!")

	return nil
}
