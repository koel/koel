package support

import (
	"io"
	"os"
)

// CopyFileInto fills the new file with the source's contents and closes it. A failure removes the new file.
func CopyFileInto(destination *os.File, source string) error {
	err := copyContents(destination, source)
	if closeErr := destination.Close(); err == nil {
		err = closeErr
	}

	if err != nil {
		_ = os.Remove(destination.Name())
	}

	return err
}

func copyContents(destination *os.File, source string) error {
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(destination, file)

	return err
}
