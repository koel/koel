package feature_test

import (
	"os"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/process"
	"go.laravel.com/processtest"

	"app/database/factories"
	"app/enums"
	"app/services/tokens"
	"app/tests"
)

func TestAUsersRoleIsSetFromTheConsole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithRole(enums.RoleUser))

	client.Command("koel:admin:set-user-role "+user.Email,
		laraveltest.Answer("What role should the user have?", "Admin"),
	).AssertSuccessful()

	assertRole(t, client, user, enums.RoleAdmin)
	client.Command("koel:admin:set-user-role nobody@koel.dev").AssertExitCode(1)
}

func TestAPasswordChangedFromTheConsoleSignsTheUserOut(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	if _, err := tokens.Issue(client.Context(), boss, tokens.EveryAbility); err != nil {
		t.Fatal(err)
	}

	client.Command("koel:admin:change-password "+boss.Email,
		laraveltest.Answer("Your desired password", newPassword),
		laraveltest.Answer("Again, just to be sure", "something else"),
		laraveltest.Answer("Your desired password", newPassword),
		laraveltest.Answer("Again, just to be sure", newPassword),
	).AssertSuccessful().AssertOutputMissing(newPassword)

	if !hasPassword(t, client, boss, newPassword) {
		t.Fatal("the password should be saved")
	}
	client.AssertDatabaseCount("personal_access_tokens", 0)
}

func TestTheSubsonicAPIKeyIsShownOnTheConsole(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Command("koel:subsonic:apikey " + user.Email).
		AssertSuccessful().
		AssertOutputContains(user.SubsonicAPIKey.Value)
}

func TestTheSchedulerIsInstalledOnceNextToOtherCronJobs(t *testing.T) {
	client := tests.New(t)
	fake := processtest.New(client).
		Respond("*crontab -l", processtest.Result{Output: "0 1 * * * backup"}).
		Respond("crontab -", processtest.Result{})

	client.Command("koel:scheduler:install").AssertSuccessful()

	fake.AssertRanWhere(func(command *process.Command) bool {
		return strings.HasPrefix(command.Input, "0 1 * * * backup\n* * * * * cd ") &&
			strings.HasSuffix(command.Input, " schedule:run >> /dev/null 2>&1\n")
	})
}

func TestAnInstalledSchedulerIsLeftAlone(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	client := tests.New(t)
	fake := processtest.New(client).
		Respond("*crontab -l", processtest.Result{Output: "* * * * * cd /koel && " + executable + " schedule:run\n"})

	client.Command("koel:scheduler:install").AssertSuccessful()

	fake.AssertNotRan("crontab -")
}

func TestTheSchedulerIsTheFirstCronJobOfAUserWithoutAny(t *testing.T) {
	for _, message := range []string{
		"no crontab for koel", "crontab: can't open 'koel': No such file or directory",
	} {
		t.Run(message, func(t *testing.T) {
			client := tests.New(t)
			fake := processtest.New(client).
				Respond("*crontab -l", processtest.Result{ExitCode: 1, ErrorOutput: message})

			client.Command("koel:scheduler:install").AssertSuccessful()

			fake.AssertRan("crontab -")
		})
	}
}

func TestACrontabThatCannotBeReadIsNotOverwritten(t *testing.T) {
	client := tests.New(t)
	fake := processtest.New(client).
		Respond("*crontab -l", processtest.Result{ExitCode: 1, ErrorOutput: "you are not allowed to use this program"})

	client.Command("koel:scheduler:install").AssertExitCode(1)

	fake.AssertNotRan("crontab -")
}
