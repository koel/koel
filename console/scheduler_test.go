package console

import "testing"

func TestTheSchedulerLineQuotesPathsForCron(t *testing.T) {
	want := `* * * * * cd '/srv/an'\''s 100'\%'' && '/srv/koel' schedule:run >> /dev/null 2>&1` + "\n"

	if line := schedulerLine("/srv/an's 100%", "/srv/koel"); line != want {
		t.Fatalf("unexpected line %s", line)
	}
}

func TestOnlyAnActiveLineOfThisKoelRunsItsSchedule(t *testing.T) {
	for line, want := range map[string]bool{
		"* * * * * cd /koel && '/koel/koel' schedule:run": true,
		"* * * * * /koel/koel schedule:run":               true,
		"# * * * * * /koel/koel schedule:run":             false,
		"* * * * * php /koel/artisan schedule:run":        false,
		"* * * * * /koel/koel koel:scan":                  false,
	} {
		if got := runsSchedule("0 1 * * * backup\n"+line+"\n", "/koel/koel"); got != want {
			t.Errorf("want %t for %s", want, line)
		}
	}
}
