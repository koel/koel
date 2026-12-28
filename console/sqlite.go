package console

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.laravel.com/config"

	koelconfig "app/config"
)

// sqliteFile is empty for any other database.
func sqliteFile(ctx context.Context) string {
	database := config.From(ctx).Database

	return koelconfig.SQLiteFile(database.Connections[database.Default].URL)
}

func absoluteSQLitePath(ctx context.Context, path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}

	return filepath.Abs(filepath.Join(config.From(ctx).App.BasePath, path))
}

// createSQLiteFile leaves an existing file alone.
func createSQLiteFile(ctx context.Context, path string) error {
	if err := prepareSQLiteFolder(ctx, path); err != nil {
		return err
	}

	absolutePath, err := absoluteSQLitePath(ctx, path)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(absolutePath, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}

	return file.Close()
}

// prepareSQLiteFolder creates only Koel's own folder: any other may be on an unmounted drive.
func prepareSQLiteFolder(ctx context.Context, path string) error {
	absolutePath, err := absoluteSQLitePath(ctx, path)
	if err != nil {
		return err
	}

	folder := filepath.Dir(absolutePath)
	if filepath.Dir(path) == koelconfig.SQLiteFolder {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return err
		}
	}

	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return fmt.Errorf("the SQLite folder %s does not exist or is not readable", folder)
	}

	return checkSQLiteFile(absolutePath)
}

func checkSQLiteFile(path string) error {
	file, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if file.IsDir() {
		return fmt.Errorf("the SQLite path %s is a folder", path)
	}

	executable, err := os.Executable()
	if err != nil {
		return err
	}

	program, err := os.Stat(executable)
	if err != nil {
		return err
	}

	if os.SameFile(file, program) {
		return fmt.Errorf("the SQLite path %s is the koel program; set DB_DATABASE to another file", path)
	}

	return nil
}
