package resources

import (
	"io/fs"
	"testing"
)

func TestViewsAreEmbeddedByTheNamesTheyAreRenderedWith(t *testing.T) {
	if _, err := fs.Stat(Views, "mails/user-invite.html"); err != nil {
		t.Fatal(err)
	}
}
