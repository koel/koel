package console

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"
)

type InstallScheduler struct{}

func (*InstallScheduler) Name() string        { return "koel:scheduler:install" }
func (*InstallScheduler) Description() string { return "Install the scheduler for Koel" }

func (*InstallScheduler) Run(ctx context.Context, c *console.Console) error {
	if runtime.GOOS == "windows" {
		c.Error("This command is only available on Linux systems.")

		return console.Exit(1)
	}

	c.Info("Trying to install Koel scheduler…")

	isNew, err := installScheduler(ctx)
	if err != nil {
		c.Errorf("Failed to install the scheduler: %s", err)

		return console.Exit(1)
	}

	if isNew {
		c.Info("Koel scheduler installed successfully.")
	} else {
		c.Info("Koel scheduler is already installed. Skipping…")
	}

	return nil
}

// installScheduler adds a crontab line that runs the schedule every minute, and returns false when there's one
// already.
func installScheduler(ctx context.Context) (bool, error) {
	crontab, err := currentCrontab(ctx)
	if err != nil {
		return false, err
	}

	directory, err := filepath.Abs(config.From(ctx).App.BasePath)
	if err != nil {
		return false, err
	}

	executable, err := os.Executable()
	if err != nil {
		return false, err
	}

	if runsSchedule(crontab, executable) {
		return false, nil
	}

	if crontab != "" && !strings.HasSuffix(crontab, "\n") {
		crontab += "\n"
	}

	return true, writeCrontab(ctx, crontab+schedulerLine(directory, executable))
}

func writeCrontab(ctx context.Context, crontab string) error {
	written, err := process.Input(crontab).Run(ctx, "crontab", "-")
	if err != nil {
		return err
	}

	return written.EnsureSuccessful()
}

// isSchedulerInstalled is false without a crontab program, as on a server that runs the schedule another way.
func isSchedulerInstalled(ctx context.Context) (bool, error) {
	crontab, err := currentCrontab(ctx)
	if errors.Is(err, exec.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	executable, err := os.Executable()

	return err == nil && runsSchedule(crontab, executable), err
}

// currentCrontab is empty only for a user without one. Any other failure must not lead to overwriting it.
func currentCrontab(ctx context.Context) (string, error) {
	listed, err := process.Env("LC_ALL", "C").Run(ctx, "crontab", "-l")
	if err != nil {
		return "", err
	}

	if listed.Failed() && isAboutMissingCrontab(listed.ErrorOutput) {
		return "", nil
	}

	return listed.Output, listed.EnsureSuccessful()
}

// isAboutMissingCrontab also knows BusyBox, which fails to open the file.
func isAboutMissingCrontab(message string) bool {
	return strings.Contains(message, "no crontab for") ||
		strings.Contains(message, "can't open") && strings.Contains(message, "No such file or directory")
}

// runsSchedule looks for a line of this Koel. One of PHP Koel or another Laravel app runs a schedule of its own.
func runsSchedule(crontab, executable string) bool {
	for line := range strings.Lines(crontab) {
		isComment := strings.HasPrefix(strings.TrimSpace(line), "#")
		isOfKoel := strings.Contains(line, executable+" schedule:run") ||
			strings.Contains(line, quoteForCrontab(executable)+" schedule:run")

		if !isComment && isOfKoel {
			return true
		}
	}

	return false
}

// hasPHPKoelSchedule looks for PHP Koel's line for this folder, which would run its own schedule on Koel's database.
func hasPHPKoelSchedule(ctx context.Context) bool {
	crontab, err := currentCrontab(ctx)
	if err != nil {
		return false
	}

	directory, err := filepath.Abs(config.From(ctx).App.BasePath)

	return err == nil && runsPHPKoelSchedule(crontab, directory)
}

// removePHPKoelSchedule removes PHP Koel's line for this folder, and returns false when there's none.
func removePHPKoelSchedule(ctx context.Context) (bool, error) {
	crontab, err := currentCrontab(ctx)
	if err != nil {
		return false, err
	}

	directory, err := filepath.Abs(config.From(ctx).App.BasePath)
	if err != nil {
		return false, err
	}

	var kept strings.Builder
	for line := range strings.Lines(crontab) {
		if !isPHPKoelSchedule(line, directory) {
			kept.WriteString(line)
		}
	}

	if kept.Len() == len(crontab) {
		return false, nil
	}

	return true, writeCrontab(ctx, kept.String())
}

func runsPHPKoelSchedule(crontab, directory string) bool {
	for line := range strings.Lines(crontab) {
		if isPHPKoelSchedule(line, directory) {
			return true
		}
	}

	return false
}

func isPHPKoelSchedule(line, directory string) bool {
	isComment := strings.HasPrefix(strings.TrimSpace(line), "#")
	unquote := strings.NewReplacer(`'`, "", `"`, "").Replace
	unquoted := unquote(line)

	return !isComment && strings.Contains(unquoted, "artisan schedule:run") && strings.Contains(unquoted, unquote(directory))
}

func schedulerLine(directory, executable string) string {
	return fmt.Sprintf(
		"* * * * * cd %s && %s schedule:run >> /dev/null 2>&1\n",
		quoteForCrontab(directory),
		quoteForCrontab(executable),
	)
}

// quoteForCrontab quotes a path for the shell. Cron itself reads an unescaped % as a new line.
func quoteForCrontab(path string) string {
	return "'" + strings.NewReplacer("'", `'\''`, "%", `'\%'`).Replace(path) + "'"
}
