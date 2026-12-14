package enums

import (
	"slices"
	"testing"
)

func TestAManagerCannotAssignRolesAboveTheirLevel(t *testing.T) {
	if got := RoleManager.Assignable(false); !slices.Equal(got, []Role{RoleUser}) {
		t.Errorf("a manager may assign %v", got)
	}
}
