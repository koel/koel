package repositories

import (
	"database/sql"
	"errors"
)

// optional turns a missing row into nil.
func optional[T any](found T, err error) (*T, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return &found, nil
}
