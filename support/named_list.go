package support

import (
	"fmt"
	"slices"
)

// Named is an entry of a NamedList.
type Named[T any] struct {
	Name  string
	Value T
}

// NamedList is a list in order that the app running Koel changes at startup by the names of its entries. Naming an
// entry the list doesn't have, or adding a name it already has, panics.
type NamedList[T any] []Named[T]

func (list *NamedList[T]) Remove(name string) {
	i := list.indexOf(name)
	*list = slices.Delete(*list, i, i+1)
}

func (list *NamedList[T]) Replace(name string, value T) {
	(*list)[list.indexOf(name)].Value = value
}

func (list *NamedList[T]) InsertBefore(name string, entry Named[T]) {
	list.insert(list.indexOf(name), entry)
}

func (list *NamedList[T]) InsertAfter(name string, entry Named[T]) {
	list.insert(list.indexOf(name)+1, entry)
}

func (list *NamedList[T]) Append(entry Named[T]) {
	list.insert(len(*list), entry)
}

func (list NamedList[T]) Values() []T {
	values := make([]T, len(list))
	for i, entry := range list {
		values[i] = entry.Value
	}

	return values
}

func (list *NamedList[T]) insert(at int, entry Named[T]) {
	if list.has(entry.Name) {
		panic(fmt.Sprintf("the list already has an entry named %q", entry.Name))
	}

	*list = slices.Insert(*list, at, entry)
}

func (list NamedList[T]) indexOf(name string) int {
	i := slices.IndexFunc(list, func(entry Named[T]) bool { return entry.Name == name })
	if i < 0 {
		panic(fmt.Sprintf("the list has no entry named %q", name))
	}

	return i
}

func (list NamedList[T]) has(name string) bool {
	return slices.ContainsFunc(list, func(entry Named[T]) bool { return entry.Name == name })
}
