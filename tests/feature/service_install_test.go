package feature_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/console"
	"app/tests"
)

type serviceInstall struct {
	client        *laraveltest.Client
	processes     *processtest.Fake
	koelFolder    string
	unitFolder    string
	systemdFolder string
	user          processtest.Answer
	owner         processtest.Answer
	systemctl     processtest.Answer
}

func newServiceInstall(t *testing.T, env map[string]string) *serviceInstall {
	t.Helper()

	install := &serviceInstall{
		koelFolder:    tempFolder(t),
		unitFolder:    t.TempDir(),
		systemdFolder: t.TempDir(),
		user:          processtest.Result{Output: "root\n"},
		owner:         processtest.Result{Output: "koel koel\n"},
		systemctl:     processtest.Result{},
	}

	settings := map[string]string{"APP_BASE_PATH": install.koelFolder, "QUEUE_CONNECTION": "database"}
	maps.Copy(settings, env)
	install.client = tests.New(t, laraveltest.Env(settings), laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Commands = slices.Clone(options.Commands)
		for i, command := range options.Commands {
			if command.Name() == "koel:service:install" {
				options.Commands[i] = &console.InstallServices{UnitFolder: install.unitFolder, SystemdFolder: install.systemdFolder}
			}
		}
	}))

	install.processes = processtest.New(install.client).
		Respond("whoami", processtest.AnswerFunc(func(*process.Command) processtest.Answer { return install.user })).
		Respond("stat *", processtest.AnswerFunc(func(*process.Command) processtest.Answer { return install.owner })).
		Respond("systemctl *", processtest.AnswerFunc(func(command *process.Command) processtest.Answer {
			if slices.Contains(command.Args, "enable") {
				return install.systemctl
			}

			return processtest.Result{}
		})).
		PreventStrayProcesses()

	return install
}

func (install *serviceInstall) unitFiles(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(install.unitFolder)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

func TestInstallingServicesWritesTheUnitsAndStartsThem(t *testing.T) {
	install := newServiceInstall(t, nil)

	install.client.Command("koel:service:install").AssertSuccessful()

	if files := install.unitFiles(t); !slices.Equal(files, []string{"koel-queue.service", "koel-watch.service", "koel.service"}) {
		t.Fatalf("unexpected unit files %v", files)
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	written, err := os.ReadFile(filepath.Join(install.unitFolder, "koel-queue.service"))
	if err != nil {
		t.Fatal(err)
	}

	want := "[Unit]\nDescription=Koel queue worker\nAfter=network.target\n\n[Service]\nUser=koel\nGroup=koel\n" +
		"WorkingDirectory=" + install.koelFolder + "\nExecStart=" + executable + " queue:work\nRestart=on-failure\n" +
		"TimeoutStopSec=10min\n\n[Install]\nWantedBy=multi-user.target\n"
	if string(written) != want {
		t.Fatalf("unexpected unit\n%s", written)
	}

	install.processes.AssertRanInOrder(
		"whoami",
		"stat -c '%U %G' "+install.koelFolder,
		"systemctl daemon-reload",
		"systemctl enable koel koel-queue koel-watch",
		"systemctl restart koel koel-queue koel-watch",
	)
}

func TestInstallingServicesMakesTheWorkerTakeTheAnalysisQueue(t *testing.T) {
	install := newServiceInstall(t, map[string]string{"AUDIO_ANALYSIS_QUEUE": "analysis"})

	install.client.Command("koel:service:install").AssertSuccessful()

	written, err := os.ReadFile(filepath.Join(install.unitFolder, "koel-queue.service"))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(written), " queue:work --queue=default,analysis\n") {
		t.Fatalf("unexpected unit\n%s", written)
	}
}

func TestInstallingServicesWithTheSyncQueueSkipsTheWorker(t *testing.T) {
	install := newServiceInstall(t, map[string]string{"QUEUE_CONNECTION": "sync"})

	install.client.Command("koel:service:install").AssertSuccessful()

	if files := install.unitFiles(t); slices.Contains(files, "koel-queue.service") {
		t.Fatalf("unexpected unit files %v", files)
	}
}

func TestInstallingServicesWithRemoteStorageSkipsTheWatcher(t *testing.T) {
	install := newServiceInstall(t, map[string]string{"STORAGE_DRIVER": "s3"})

	install.client.Command("koel:service:install").AssertSuccessful()

	if files := install.unitFiles(t); slices.Contains(files, "koel-watch.service") {
		t.Fatalf("unexpected unit files %v", files)
	}
}

func TestInstallingServicesNeedsSystemd(t *testing.T) {
	install := newServiceInstall(t, nil)
	if err := os.Remove(install.systemdFolder); err != nil {
		t.Fatal(err)
	}

	install.client.Command("koel:service:install").AssertExitCode(1)

	install.processes.AssertNothingRan()
}

func TestInstallingServicesNeedsRoot(t *testing.T) {
	install := newServiceInstall(t, nil)
	install.user = processtest.Result{Output: "koel\n"}

	install.client.Command("koel:service:install").AssertExitCode(1)

	install.processes.AssertRanInOrder("whoami")
}

func TestInstallingServicesRefusesAFolderOfRoot(t *testing.T) {
	install := newServiceInstall(t, nil)
	install.owner = processtest.Result{Output: "root root\n"}

	install.client.Command("koel:service:install").AssertExitCode(1)

	if files := install.unitFiles(t); len(files) > 0 {
		t.Fatalf("unexpected unit files %v", files)
	}

	install.processes.AssertRanInOrder("whoami", "stat -c '%U %G' "+install.koelFolder)
}

func TestInstallingServicesFailsWhenSystemctlFails(t *testing.T) {
	install := newServiceInstall(t, nil)
	install.systemctl = processtest.Result{ExitCode: 1}

	install.client.Command("koel:service:install").AssertExitCode(1)

	install.processes.AssertNotRan("systemctl restart koel koel-queue koel-watch")
}

func TestInstallingServicesRemovesTheUnitsNoLongerNeeded(t *testing.T) {
	install := newServiceInstall(t, map[string]string{"QUEUE_CONNECTION": "sync"})
	other := filepath.Join(install.unitFolder, "koel-other.service")
	for _, path := range []string{filepath.Join(install.unitFolder, "koel-queue.service"), other} {
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	install.client.Command("koel:service:install").AssertSuccessful()

	if files := install.unitFiles(t); !slices.Equal(files, []string{"koel-other.service", "koel-watch.service", "koel.service"}) {
		t.Fatalf("unexpected unit files %v", files)
	}

	install.processes.AssertRanInOrder(
		"whoami",
		"stat -c '%U %G' "+install.koelFolder,
		"systemctl disable --now koel-queue",
		"systemctl daemon-reload",
		"systemctl enable koel koel-watch",
		"systemctl restart koel koel-watch",
	)
}
