package repositories

import (
	"net/http"
	"reflect"

	"go.laravel.com/db"
)

// optional turns a missing row into nil.
func optional[T any](found T, err error) (*T, error) {
	switch {
	case db.IsNotFound(err):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return &found, nil
}

func keyBy[K comparable, T any](rows []T, keyOf func(T) K) map[K]T {
	byKey := make(map[K]T, len(rows))
	for _, row := range rows {
		byKey[keyOf(row)] = row
	}

	return byKey
}

// ModelNotFoundError names the model a query found no row of.
type ModelNotFoundError struct{ model string }

func (err *ModelNotFoundError) Error() string {
	return "No query results for model `" + err.model + "`."
}

func (err *ModelNotFoundError) StatusCode() int { return http.StatusNotFound }

func orModelNotFound[T any](found T, err error) (T, error) {
	if db.IsNotFound(err) {
		return found, &ModelNotFoundError{model: reflect.TypeFor[T]().Name()}
	}

	return found, err
}
