package repositories

import "go.laravel.com/db"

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
