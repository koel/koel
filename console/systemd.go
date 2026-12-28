package console

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/process"

	"app/enums"
	"app/services"
)

type InstallServices struct {
	UnitFolder    string
	SystemdFolder string
}

func (*InstallServices) Name() string        { return "koel:service:install" }
func (*InstallServices) Description() string { return "Run Koel as systemd services" }

func (install *InstallServices) Run(ctx context.Context, c *console.Console) error {
	if info, err := os.Stat(install.SystemdFolder); err != nil || !info.IsDir() {
		c.Errorf("This command needs Linux with systemd. See %s/guide/getting-started#running-koel-as-a-service", docsURL)

		return console.Exit(1)
	}

	whoami, err := process.Run(ctx, "whoami")
	if err != nil {
		return err
	}

	if strings.TrimSpace(whoami.Output) != "root" {
		c.Error("Run it with sudo.")

		return console.Exit(1)
	}

	names, err := install.installUnits(ctx)
	if errors.Is(err, errOwnedByRoot) {
		c.Error("Koel's folder belongs to root. Give it to a normal user first.")

		return console.Exit(1)
	}

	if err != nil {
		c.Errorf("Failed to set up the services: %s", err)

		return console.Exit(1)
	}

	c.Successf("Running %s.", strings.Join(names, ", "))

	return nil
}

var errOwnedByRoot = errors.New("koel's folder belongs to root")

func (install *InstallServices) installUnits(ctx context.Context) ([]string, error) {
	directory, err := filepath.Abs(config.From(ctx).App.BasePath)
	if err != nil {
		return nil, err
	}

	owner, err := folderOwner(ctx, directory)
	if err != nil {
		return nil, err
	}

	if owner.user == "root" {
		return nil, errOwnedByRoot
	}

	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}

	var names []string
	for _, unit := range koelUnits(ctx) {
		path := filepath.Join(install.UnitFolder, unit.name+".service")
		if !unit.needed {
			if err := removeUnit(ctx, unit.name, path); err != nil {
				return nil, err
			}

			continue
		}

		if err := os.WriteFile(path, []byte(unit.render(owner, directory, executable)), 0o644); err != nil {
			return nil, err
		}
		names = append(names, unit.name)
	}

	for _, args := range [][]string{{"daemon-reload"}, append([]string{"enable"}, names...), append([]string{"restart"}, names...)} {
		if err := systemctl(ctx, args...); err != nil {
			return nil, err
		}
	}

	return names, nil
}

type account struct {
	user, group string
}

func folderOwner(ctx context.Context, directory string) (account, error) {
	stat, err := process.Run(ctx, "stat", "-c", "%U %G", directory)
	if err != nil {
		return account{}, err
	}

	if err := stat.EnsureSuccessful(); err != nil {
		return account{}, err
	}

	user, group, _ := strings.Cut(strings.TrimSpace(stat.Output), " ")

	return account{user: user, group: group}, nil
}

type serviceUnit struct {
	name, description, command, extra string
	needed                            bool
}

func koelUnits(ctx context.Context) []serviceUnit {
	queue := config.From(ctx).Queue
	driver := queue.Connections[queue.Default].Driver
	worker := "queue:work"
	if name := services.From(ctx).Koel.AudioAnalysisQueue; name != "" {
		worker += " --queue=default," + name
	}

	return []serviceUnit{
		{name: "koel", description: "Koel", command: "serve", needed: true},
		{
			name: "koel-queue", description: "Koel queue worker", command: worker, extra: "TimeoutStopSec=10min\n",
			needed: driver != "sync" && driver != "discard",
		},
		{
			name: "koel-watch", description: "Koel folder watcher", command: "koel:watch",
			needed: services.From(ctx).Koel.StorageDriver == enums.LocalStorage,
		},
	}
}

func removeUnit(ctx context.Context, name, path string) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err := systemctl(ctx, "disable", "--now", name); err != nil {
		return err
	}

	return os.Remove(path)
}

func (unit serviceUnit) render(owner account, directory, executable string) string {
	return fmt.Sprintf(`[Unit]
Description=%s
After=network.target

[Service]
User=%s
Group=%s
WorkingDirectory=%s
ExecStart=%s %s
Restart=on-failure
%s
[Install]
WantedBy=multi-user.target
`, unit.description, owner.user, owner.group, directory, executable, unit.command, unit.extra)
}

func systemctl(ctx context.Context, args ...string) error {
	ran, err := process.Run(ctx, "systemctl", args...)
	if err != nil {
		return err
	}

	return ran.EnsureSuccessful()
}
