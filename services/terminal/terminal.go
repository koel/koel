// Package terminal runs this program again in the same terminal.
package terminal

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"

	"go.laravel.com/console"
)

// RunAgain repeats the command in a new process, which the terminal's prompts and output belong to. Without the
// variables inherited from this process, the new one reads them from .env.
func RunAgain(ctx context.Context, withoutVariables []string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}

	again := exec.CommandContext(ctx, executable, os.Args[1:]...)
	again.Stdin, again.Stdout, again.Stderr = os.Stdin, os.Stdout, os.Stderr
	again.Env = slices.DeleteFunc(os.Environ(), func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")

		return slices.Contains(withoutVariables, name)
	})

	err = again.Run()
	if exited := new(exec.ExitError); errors.As(err, &exited) {
		return console.Exit(exited.ExitCode())
	}

	return err
}
