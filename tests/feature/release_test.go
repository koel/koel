package feature_test

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/processtest"

	"app/tests"
)

func enterCheckoutAtVersion(t *testing.T, version string) {
	t.Helper()

	t.Chdir(t.TempDir())
	if err := os.Mkdir("config", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("config/version.go", []byte("package config\n\nconst Version = \""+version+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertVersionInCheckout(t *testing.T, version string) {
	t.Helper()

	source, err := os.ReadFile("config/version.go")
	if err != nil {
		t.Fatal(err)
	}
	if want := "package config\n\nconst Version = \"" + version + "\"\n"; string(source) != want {
		t.Fatalf("got %q, want %q", source, want)
	}
}

func onMain(client *laraveltest.Client) *processtest.Fake {
	return processtest.New(client).Respond("git branch --show-current", processtest.Result{Output: "main\n"})
}

func hasTagged(processes *processtest.Fake) bool {
	for _, command := range processes.Ran() {
		if strings.HasPrefix(command.String(), "git tag") {
			return true
		}
	}

	return false
}

func TestAReleaseBumpsCommitsAndTagsTheVersion(t *testing.T) {
	for argument, version := range map[string]string{
		"patch": "v10.0.1", "minor": "v10.1.0", "major": "v11.0.0", "v12.3.4": "v12.3.4",
	} {
		t.Run(argument, func(t *testing.T) {
			client := tests.New(t)
			enterCheckoutAtVersion(t, "v10.0.0")
			processes := onMain(client)

			client.Command("koel:release " + argument).AssertSuccessful()

			assertVersionInCheckout(t, version)
			processes.AssertRanInOrder(
				"git branch --show-current",
				"git status --porcelain",
				"git fetch",
				"git add config/version.go",
				"git commit -m 'chore(release): bump version to "+version+"'",
				"git push",
				"git tag "+version,
				"git tag latest -f",
				"git push origin "+version,
				"git push origin latest -f",
			)
		})
	}
}

func TestACustomVersionIsAskedWhenNoneIsGiven(t *testing.T) {
	client := tests.New(t)
	enterCheckoutAtVersion(t, "v10.0.0")
	onMain(client)

	client.Command("koel:release",
		laraveltest.Answer("What are we releasing?", "Custom"),
		laraveltest.Answer("Enter the version you want to release", "10.5.0"),
	).AssertSuccessful()

	assertVersionInCheckout(t, "v10.5.0")
}

func TestOnlyACleanMainBranchIsReleased(t *testing.T) {
	for name, outputs := range map[string][2]string{
		"another branch":      {"feature", ""},
		"uncommitted changes": {"main", " M main.go"},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			enterCheckoutAtVersion(t, "v10.0.0")
			processes := processtest.New(client).
				Respond("git branch --show-current", processtest.Result{Output: outputs[0]}).
				Respond("git status --porcelain", processtest.Result{Output: outputs[1]})

			client.Command("koel:release patch").AssertExitCode(1)

			assertVersionInCheckout(t, "v10.0.0")
			if hasTagged(processes) {
				t.Fatal("nothing should be tagged")
			}
		})
	}
}

func TestAReleaseStopsAtTheFirstGitFailure(t *testing.T) {
	client := tests.New(t)
	enterCheckoutAtVersion(t, "v10.0.0")
	processes := onMain(client).Respond("git push", processtest.Result{ExitCode: 1, ErrorOutput: "rejected"})

	client.Command("koel:release patch").AssertExitCode(1)

	if hasTagged(processes) {
		t.Fatal("nothing should be tagged")
	}
}
