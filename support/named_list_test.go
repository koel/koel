package support

import (
	"slices"
	"testing"
)

func letters() NamedList[string] {
	return NamedList[string]{{"a", "A"}, {"b", "B"}, {"c", "C"}}
}

func assertValues(t *testing.T, list NamedList[string], want ...string) {
	t.Helper()

	if got := list.Values(); !slices.Equal(got, want) {
		t.Errorf("the list is %v, not %v", got, want)
	}
}

func assertPanics(t *testing.T, change func()) {
	t.Helper()

	defer func() {
		if recover() == nil {
			t.Error("the change didn't panic")
		}
	}()

	change()
}

func TestAnEntryIsRemovedByName(t *testing.T) {
	list := letters()
	list.Remove("b")

	assertValues(t, list, "A", "C")
}

func TestAnEntryIsReplacedInItsPlace(t *testing.T) {
	list := letters()
	list.Replace("b", "X")

	assertValues(t, list, "A", "X", "C")
}

func TestAnEntryIsInsertedBeforeANamedOne(t *testing.T) {
	list := letters()
	list.InsertBefore("a", Named[string]{"x", "X"})

	assertValues(t, list, "X", "A", "B", "C")
}

func TestAnEntryIsInsertedAfterANamedOne(t *testing.T) {
	list := letters()
	list.InsertAfter("c", Named[string]{"x", "X"})

	assertValues(t, list, "A", "B", "C", "X")
}

func TestAnEntryIsAppended(t *testing.T) {
	list := letters()
	list.Append(Named[string]{"x", "X"})

	assertValues(t, list, "A", "B", "C", "X")
}

func TestNamingAMissingEntryPanics(t *testing.T) {
	list := letters()

	assertPanics(t, func() { list.InsertAfter("x", Named[string]{"y", "Y"}) })
}

func TestAddingANameTheListHasPanics(t *testing.T) {
	list := letters()

	assertPanics(t, func() { list.Append(Named[string]{"a", "X"}) })
}
