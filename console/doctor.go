package console

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/mail"
	"go.laravel.com/process"
	"go.laravel.com/queue"
	"go.laravel.com/str"

	"app/enums"
	"app/repositories"
	"app/services"
	"app/services/lastfm"
	"app/services/library"
	"app/services/license"
	"app/services/settings"
	"app/services/songstorage"
	"app/services/spotify"
	"app/services/users"
	"app/services/youtube"
)

const (
	reportWidth = 80

	// longestWait is how long a job waits before it's clear that no worker takes it.
	longestWait = 5 * time.Minute
)

type Doctor struct{}

func (*Doctor) Name() string        { return "koel:doctor" }
func (*Doctor) Description() string { return "Check Koel setup" }

func (*Doctor) Run(ctx context.Context, c *console.Console) error {
	if runtime.GOOS == "windows" {
		c.Error("This command is only available on Linux systems.")

		return console.Exit(1)
	}

	c.Info("Checking Koel setup...")
	c.NewLine()

	whoami, err := process.Run(ctx, "whoami")
	if err != nil {
		return err
	}

	if strings.TrimSpace(whoami.Output) == "root" {
		c.Error("This command cannot be run as root.")

		return console.Exit(1)
	}

	report := &setupReport{console: c}
	checkSettings(ctx, report)
	checkDirectories(ctx, report)
	checkDatabaseAndStorage(ctx, report)
	checkSearch(ctx, report)
	checkAPI(ctx, report)
	checkFFmpeg(ctx, report)
	report.success("Image processing", "webp")
	checkOnlineServices(ctx, report)
	checkMailer(ctx, report)
	checkScheduler(ctx, report)
	checkQueueWorker(ctx, report)
	checkFailedJobs(ctx, report)
	checkLicense(ctx, report)
	report.finish()

	return nil
}

// setupReport has one line per check, and lists the failures behind them at the end.
type setupReport struct {
	console  *console.Console
	failures []string
}

func (report *setupReport) line(color, label, value string) {
	dots := strings.Repeat(".", max(0, reportWidth-utf8.RuneCountInString(label)-utf8.RuneCountInString(value)-2))
	value = console.Escape(value)
	if color != "" {
		value = fmt.Sprintf("<fg=%s>%s</>", color, value)
	}

	report.console.Markup(fmt.Sprintf("  %s <fg=gray>%s</> %s", console.Escape(label), dots, value))
}

func (report *setupReport) info(label, value string)    { report.line("", label, value) }
func (report *setupReport) success(label, value string) { report.line("green", label, value) }
func (report *setupReport) warning(label, value string) { report.line("yellow", label, value) }

func (report *setupReport) failure(label, value string, err error) {
	report.failures = append(report.failures, fmt.Sprintf("%s: %s", label, err))
	report.line("red", label, value)
}

func (report *setupReport) outcome(label string, err error) {
	if err != nil {
		report.failure(label, "ERROR", err)
	} else {
		report.success(label, "OK")
	}
}

func (report *setupReport) finish() {
	report.console.NewLine()

	if len(report.failures) == 0 {
		report.console.Success("Your Koel setup should be good to go!")

		return
	}

	report.console.Error("There are errors in your Koel setup. Koel will not work properly.")
	report.console.Error("The list of errors is as follows:")
	for i, failure := range report.failures {
		report.console.Markup(fmt.Sprintf("  <fg=red>[%d]</> %s", i, console.Escape(failure)))
	}
}

func checkSettings(ctx context.Context, report *setupReport) {
	for _, fix := range services.From(ctx).OutdatedSettings {
		report.warning(fix, "WARNING")
	}
}

// checkDirectories leaves the missing ones for Koel to create, or they would belong to whoever runs the command.
func checkDirectories(ctx context.Context, report *setupReport) {
	cfg := config.From(ctx)
	check := func(name, directory string) {
		existing := nearestExisting(directory)
		label := fmt.Sprintf("%s directory %s is readable/writable", name, directory)
		if existing != directory {
			label = fmt.Sprintf("%s directory %s can be created", name, directory)
		}
		report.outcome(label, tryWriting(existing))
	}

	check("Artifacts", services.From(ctx).Koel.ArtifactPath(""))
	if cfg.Session.Driver == "file" {
		check("Session", cfg.App.StoragePath("framework", "sessions"))
	}
	if images, isLocal := cfg.Filesystems.Disks["images"].(config.LocalDisk); isLocal {
		directory := images.Root
		if !filepath.IsAbs(directory) {
			directory = filepath.Join(cfg.App.BasePath, directory)
		}
		check("Image storage", directory)
	}
}

func nearestExisting(directory string) string {
	for {
		_, err := os.Stat(directory)
		parent := filepath.Dir(directory)
		if !errors.Is(err, fs.ErrNotExist) || parent == directory {
			return directory
		}
		directory = parent
	}
}

func tryWriting(directory string) error {
	if _, err := os.ReadDir(directory); err != nil {
		return err
	}

	file, err := os.CreateTemp(directory, ".koel-doctor-*")
	if err != nil {
		return err
	}

	return errors.Join(file.Close(), os.Remove(file.Name()))
}

func checkDatabaseAndStorage(ctx context.Context, report *setupReport) {
	_, err := repositories.CountUsers(ctx)
	report.outcome("Checking database connection", err)
	if err != nil {
		report.warning("Storage type", "UNKNOWN")

		return
	}

	storage := services.From(ctx).Koel.StorageDriver.UploadStorage()
	label := fmt.Sprintf("Media storage setup (%s)", storage.DriverName())

	isSupported, err := songstorage.IsSupported(ctx, storage)
	switch {
	case err != nil:
		report.outcome(label, err)
	case !isSupported:
		report.line("red", "Media storage driver "+storage.DriverName(), "Not supported")
	case storage == enums.LocalStorage:
		checkLocalStorage(ctx, report, label)
	default:
		report.outcome(label, songstorage.TryWriting(ctx, storage))
	}
}

func checkLocalStorage(ctx context.Context, report *setupReport, label string) {
	mediaPath, err := library.MediaPath(ctx)
	if mediaPath == "" && err == nil {
		report.warning("Media path", "Not set")

		return
	}

	if err == nil {
		err = tryWriting(mediaPath)
	}
	report.outcome(label, err)
}

func checkSearch(ctx context.Context, report *setupReport) {
	engine := config.From(ctx).Search.Engine
	switch engine {
	case "database":
		engine = "the database"
	case "discard":
		engine = "nothing"
	}

	report.outcome(fmt.Sprintf("Full-text search (using %s)", engine), repositories.TrySearching(ctx))
}

func checkAPI(ctx context.Context, report *setupReport) {
	url := strings.TrimRight(config.From(ctx).App.URL, "/") + "/api/ping"
	_, err := httpclient.EnsureSuccessful().Get(ctx, url)
	report.outcome("API is healthy", err)
}

func checkFFmpeg(ctx context.Context, report *setupReport) {
	if path := services.From(ctx).Streaming.FFmpegPath(); path != "" {
		report.success(fmt.Sprintf("FFmpeg binary %s is executable", path), "OK")
	} else {
		report.warning("FFmpeg is not found. Transcoding will not be available.", "WARNING")
	}
}

func checkOnlineServices(ctx context.Context, report *setupReport) {
	koel := services.From(ctx).Koel
	check := func(label string, isConfigured bool, try func(ctx context.Context) error) {
		if isConfigured {
			report.outcome(label, try(ctx))
		} else {
			report.warning(label, "Not available")
		}
	}

	check("Last.fm integration", koel.HasLastFMCredentials(), lastfm.TryLookup)

	apiKey, err := youTubeAPIKey(ctx)
	check("YouTube integration", apiKey != "" || err != nil, func(ctx context.Context) error {
		if err != nil {
			return err
		}

		return youtube.TrySearching(ctx, apiKey)
	})

	check("Spotify integration", koel.UsesSpotify(), spotify.TryLookup)
}

func youTubeAPIKey(ctx context.Context) (string, error) {
	organization, err := users.DefaultOrganization(ctx)
	if err != nil {
		return "", err
	}

	return settings.YouTubeAPIKeyOf(ctx, organization.ID)
}

type testEmail struct{}

func (testEmail) Build(context.Context) mail.Message {
	return mail.Message{Subject: "Koel test email", Text: "This is a test email."}
}

func checkMailer(ctx context.Context, report *setupReport) {
	const label = "Mailer configuration"

	if mailer := config.From(ctx).Mail.Mailer; mailer == "" || mailer == "log" {
		report.warning(label, "Not available")

		return
	}

	recipient := mail.Address{Email: str.ULID() + "@mailinator.com"}
	report.outcome(label, mail.To(recipient).Send(ctx, testEmail{}))
}

func checkScheduler(ctx context.Context, report *setupReport) {
	const label = "Koel scheduler status"

	isInstalled, err := isSchedulerInstalled(ctx)
	switch {
	case err != nil:
		report.outcome(label, err)
	case isInstalled:
		report.success(label, "Installed")
	default:
		report.warning(label, "Not installed")
	}

	if hasPHPKoelSchedule(ctx) {
		report.warning("Remove PHP Koel's schedule:run line from the crontab", "WARNING")
	}
}

func checkQueueWorker(ctx context.Context, report *setupReport) {
	const label = "Queue worker"

	cfg := config.From(ctx).Queue
	if driver := cfg.Connections[cfg.Default].Driver; driver == "sync" || driver == "discard" {
		report.info(label, "Not needed")

		return
	}

	sizes, _, err := queue.From(ctx).Sizes(ctx, cfg.Default, "")
	isStuck := sizes.Reserved == 0 && !sizes.OldestPending.IsZero() && date.Now(ctx).Sub(sizes.OldestPending) > longestWait
	if isStuck {
		err = fmt.Errorf("a job has waited over %d minutes. Is the queue worker running?", int(longestWait.Minutes()))
	}
	report.outcome(label, err)
}

func checkFailedJobs(ctx context.Context, report *setupReport) {
	const label = "Failed jobs in the last day"

	failed := config.From(ctx).Queue.Failed
	if failed.Discard {
		return
	}

	count, err := repositories.CountFailedJobsSince(ctx, failed, date.Now(ctx).Add(-24*time.Hour))
	switch {
	case err != nil:
		report.outcome(label, err)
	case count == 0:
		report.success(label, "None")
	default:
		report.warning(label, strconv.Itoa(count))
	}
}

func checkLicense(ctx context.Context, report *setupReport) {
	const label = "Koel Plus license status"

	status, err := license.FreshStatusOf(ctx, services.From(ctx).License)
	switch {
	case err != nil:
		report.failure("Cannot check for Koel Plus license status", "WARNING", err)
	case status.Kind == enums.LicenseUnknown:
		report.warning("Cannot check for Koel Plus license status", "WARNING")
	case status.Kind == enums.NoLicense:
		report.info(label, "Not available")
	case status.Kind == enums.LicenseValid:
		report.success(label, "Active")
	default:
		report.failure(label, "Invalid", errors.New("invalid"))
	}
}
