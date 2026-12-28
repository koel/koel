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

func TestOnlyAnActiveArtisanLineInThisFolderIsPHPKoels(t *testing.T) {
	for line, want := range map[string]bool{
		"* * * * * cd /koel && php artisan schedule:run":   true,
		"* * * * * php /koel/artisan schedule:run":         true,
		"* * * * * php '/koel/artisan' schedule:run":       true,
		"# * * * * * cd /koel && php artisan schedule:run": false,
		"* * * * * cd /other && php artisan schedule:run":  false,
		"* * * * * cd /koel && ./koel schedule:run":        false,
	} {
		if got := runsPHPKoelSchedule("0 1 * * * backup\n"+line+"\n", "/koel"); got != want {
			t.Errorf("want %t for %s", want, line)
		}
	}
}

func TestAFolderWithAQuoteInItsNameFindsItsArtisanLine(t *testing.T) {
	if !runsPHPKoelSchedule(`* * * * * cd "/srv/koel's" && php artisan schedule:run`+"\n", "/srv/koel's") {
		t.Fatal("the line should be found")
	}
}
