package feature_test

import (
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/queue"

	"app/jobs"
	"app/services"
	"app/tests"
)

type checkup struct {
	client    *laraveltest.Client
	requests  *httpclienttest.Fake
	processes *processtest.Fake
	crontab   processtest.Answer
}

func newCheckup(t *testing.T, env map[string]string) *checkup {
	t.Helper()

	settings := map[string]string{
		"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://koel.example.com", "ARTIFACTS_PATH": tempFolder(t), "FFMPEG_PATH": "/bin/sh",
	}
	maps.Copy(settings, env)
	client := tests.New(t, laraveltest.Env(settings), laraveltest.FakeDisk("images"))
	configureMediaPath(t, client, tempFolder(t))

	created := &checkup{
		client:  client,
		crontab: processtest.Result{Output: "* * * * * somebody-else\n"},
		requests: httpclienttest.New(client).
			Respond("https://koel.example.com/api/ping", httpclienttest.Text("")).
			PreventStrayRequests(),
	}
	created.processes = processtest.New(client).
		Respond("whoami", processtest.Result{Output: "koel\n"}).
		Respond("crontab *", processtest.AnswerFunc(func(*process.Command) processtest.Answer { return created.crontab })).
		PreventStrayProcesses()

	return created
}

// assertReports looks for the label and the value that end up on one line.
func (checkup *checkup) assertReports(t *testing.T, lines map[string]string) {
	t.Helper()

	output := checkup.client.Command("koel:doctor").AssertSuccessful().Stdout
	for label, value := range lines {
		isReported := false
		for line := range strings.Lines(output) {
			line = strings.TrimSpace(line)
			isReported = isReported || strings.HasPrefix(line, label+" .") && strings.HasSuffix(line, ". "+value)
		}

		if !isReported {
			t.Errorf("%s isn't %s in\n%s", label, value, output)
		}
	}
}

func TestTheDoctorFindsNothingWrongWithAWorkingSetup(t *testing.T) {
	newCheckup(t, nil).client.Command("koel:doctor").
		AssertSuccessful().
		AssertErrorOutputContains("Your Koel setup should be good to go!")
}

func TestTheDoctorFollowsTheAppsLicense(t *testing.T) {
	checkup := newCheckup(t, nil)
	services.From(checkup.client.Context()).License = licenseWithoutStoredKey{}

	checkup.assertReports(t, map[string]string{"Koel Plus license status": "Active"})
}

func TestTheDoctorListsWhatIsWrong(t *testing.T) {
	checkup := newCheckup(t, map[string]string{"APP_URL": "https://broken.example.com", "FFMPEG_PATH": "/missing"})
	checkup.requests.Respond("https://broken.example.com/api/ping", httpclienttest.Status(http.StatusBadGateway))
	configureMediaPath(t, checkup.client, "/missing")

	checkup.assertReports(t, map[string]string{
		"API is healthy":              "ERROR",
		"Media storage setup (local)": "ERROR",
		"FFmpeg is not found. Transcoding will not be available.": "WARNING",
		"Mailer configuration":  "Not available",
		"Koel scheduler status": "Not installed",
	})
	checkup.client.Command("koel:doctor").
		AssertErrorOutputContains("There are errors in your Koel setup.").
		AssertOutputContains("[0] Media storage setup (local): open /missing").
		AssertOutputContains("[1] API is healthy")
}

func TestTheDoctorAsksTheOnlineServicesThatAreSetUp(t *testing.T) {
	assertReports := func(checkup *checkup, outcome string) {
		t.Helper()
		checkup.assertReports(t, map[string]string{
			"Last.fm integration": outcome, "YouTube integration": outcome, "Spotify integration": outcome,
		})
	}
	assertReports(newCheckup(t, nil), "Not available")

	setUp := map[string]string{
		"LASTFM_API_KEY": "key", "LASTFM_API_SECRET": "secret", "YOUTUBE_API_KEY": "key",
		"SPOTIFY_CLIENT_ID": "id", "SPOTIFY_CLIENT_SECRET": "secret",
	}
	token := httpclienttest.JSON(object{"access_token": "token"})

	answering := newCheckup(t, setUp)
	answering.requests.
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{"artist": object{"name": "Pink Floyd"}})).
		Respond("www.googleapis.com/*", httpclienttest.JSON(object{"items": []object{}})).
		Respond("accounts.spotify.com/*", token).
		Respond("api.spotify.com/*", httpclienttest.JSON(object{"artists": object{"items": []object{
			{"images": []object{{"url": "https://example.com/image.jpg"}}},
		}}}))
	assertReports(answering, "OK")

	refusing := newCheckup(t, setUp)
	refusing.requests.
		Respond("ws.audioscrobbler.com/*", httpclienttest.JSON(object{})).
		Respond("www.googleapis.com/*", httpclienttest.Status(http.StatusForbidden)).
		Respond("accounts.spotify.com/*", token).
		Respond("api.spotify.com/*", httpclienttest.JSON(object{}))
	assertReports(refusing, "ERROR")
}

func TestTheDoctorLeavesMissingDirectoriesAlone(t *testing.T) {
	root := tempFolder(t)
	missing := filepath.Join(root, "not", "yet")
	checkup := newCheckup(t, map[string]string{"ARTIFACTS_PATH": missing})

	checkup.client.Command("koel:doctor").
		AssertOutputContains("Artifacts directory " + missing + " can be created").
		AssertErrorOutputContains("Your Koel setup should be good to go!")

	if entries, err := os.ReadDir(root); err != nil || len(entries) > 0 {
		t.Errorf("left %v behind, %v", entries, err)
	}
}

func TestTheDoctorAcceptsASystemWithoutCrontab(t *testing.T) {
	checkup := newCheckup(t, nil)
	checkup.crontab = processtest.FailedToStart(exec.ErrNotFound)

	checkup.assertReports(t, map[string]string{"Koel scheduler status": "Not installed"})
	checkup.client.Command("koel:doctor").AssertErrorOutputContains("Your Koel setup should be good to go!")
}

func TestTheDoctorRefusesToRunAsRoot(t *testing.T) {
	client := tests.New(t)
	processtest.New(client).Respond("whoami", processtest.Result{Output: "root\n"}).PreventStrayProcesses()

	client.Command("koel:doctor").AssertExitCode(1)
}

func TestTheDoctorSendsATestEmail(t *testing.T) {
	checkup := newCheckup(t, map[string]string{"MAIL_MAILER": "smtp"})
	sent := mailtest.New(checkup.client)

	checkup.assertReports(t, map[string]string{"Mailer configuration": "OK"})

	if count := len(sent.Emails()); count != 1 {
		t.Errorf("sent %d emails", count)
	}
}

func TestTheDoctorNoticesWhenNoWorkerTakesJobs(t *testing.T) {
	checkup := newCheckup(t, map[string]string{"QUEUE_CONNECTION": "database"})
	if _, err := queue.Dispatch(checkup.client.Context(), jobs.PublicizePlaylistSongs{PlaylistID: "any"}); err != nil {
		t.Fatal(err)
	}

	checkup.assertReports(t, map[string]string{"Queue worker": "OK"})
	checkup.client.Travel(6 * time.Minute)
	checkup.assertReports(t, map[string]string{"Queue worker": "ERROR"})
}

func TestTheDoctorCountsRecentlyFailedJobs(t *testing.T) {
	checkup := newCheckup(t, nil)
	checkup.assertReports(t, map[string]string{"Queue worker": "Not needed", "Failed jobs in the last day": "None"})

	for id, age := range map[string]time.Duration{"recent": time.Hour, "old": 48 * time.Hour} {
		err := db.Table("failed_jobs").Insert(checkup.client.Context(), db.Values{
			"job_id": id, "connection": "database", "queue": "default", "payload": "{}", "error": "", "failed_at": checkup.client.Now().Add(-age),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	checkup.assertReports(t, map[string]string{"Failed jobs in the last day": "1"})
}

func TestTheScheduleLeavesOutWhatIsTurnedOff(t *testing.T) {
	output := tests.New(t).Command("schedule:list").AssertSuccessful().Stdout
	for _, name := range []string{
		"prune-users", "koel:prune", "koel:clean-up-temp-files", "koel:clean-up-duplicate-uploads", "koel:scan", "koel:podcasts:sync",
	} {
		if count := strings.Count(output, name); count != 1 {
			t.Errorf("%s is scheduled %d times in\n%s", name, count, output)
		}
	}

	tests.New(t, laraveltest.Env(map[string]string{"STORAGE_DRIVER": "s3", "PODCASTS_ENABLED": "false"})).
		Command("schedule:list").
		AssertOutputMissing("koel:scan").
		AssertOutputMissing("koel:podcasts:sync")
}

func TestTheDoctorWarnsOfOutdatedSettings(t *testing.T) {
	checkup := newCheckup(t, map[string]string{"SCOUT_PREFIX": "koel_"})

	checkup.assertReports(t, map[string]string{
		"Rename SCOUT_PREFIX to SEARCH_PREFIX, then run koel:search:import": "WARNING",
	})
}

func TestTheDoctorWarnsOfPHPKoelsCronLine(t *testing.T) {
	checkup := newCheckup(t, nil)
	directory := config.From(checkup.client.Context()).App.BasePath
	checkup.crontab = processtest.Result{Output: "* * * * * cd " + directory + " && php artisan schedule:run\n"}

	checkup.assertReports(t, map[string]string{"Remove PHP Koel's schedule:run line from the crontab": "WARNING"})
}
