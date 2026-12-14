package console

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/process"
)

const (
	releaseBranch = "main"
	versionFile   = "config/version.go"
)

var versionConstant = regexp.MustCompile(`(const Version = ")([^"]+)(")`)

type Release struct{}

func (*Release) Name() string        { return "koel:release" }
func (*Release) Description() string { return "Tag and release a new version of Koel" }

func (*Release) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "version",
		Description: `The version to release, or "patch", "minor", "major" for auto-increment`,
	}}
}

func (*Release) Run(ctx context.Context, c *console.Console) error {
	ready, err := isReadyForRelease(ctx, c)
	if err != nil {
		return err
	}
	if !ready {
		return console.Exit(1)
	}

	if err := runGit(ctx, "fetch"); err != nil {
		return err
	}

	source, err := os.ReadFile(versionFile)
	if err != nil {
		return err
	}

	current, err := versionIn(source)
	if err != nil {
		return err
	}
	c.Note("Current version", tagOf(current))

	given := ""
	if len(c.Args) > 0 {
		given = c.Args[0]
	}
	next, err := versionToRelease(ctx, c, current, given)
	if err != nil {
		return err
	}

	return releaseVersion(ctx, c, source, tagOf(next))
}

func isReadyForRelease(ctx context.Context, c *console.Console) (bool, error) {
	branch, err := gitOutput(ctx, "branch", "--show-current")
	if err != nil {
		return false, err
	}
	if branch != releaseBranch {
		c.Errorf("You must be on the %s branch to release a new version (Current branch: '%s'.)", releaseBranch, branch)

		return false, nil
	}

	changes, err := gitOutput(ctx, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	if changes != "" {
		c.Error("Your working directory is not clean. Please commit or stash your changes before proceeding.")

		return false, nil
	}

	return true, nil
}

func versionIn(source []byte) (*semver.Version, error) {
	match := versionConstant.FindSubmatch(source)
	if match == nil {
		return nil, errors.New(versionFile + " doesn't hold a version")
	}

	return parseVersion(string(match[2]))
}

func versionToRelease(ctx context.Context, c *console.Console, current *semver.Version, given string) (*semver.Version, error) {
	patch, minor, major := current.IncPatch(), current.IncMinor(), current.IncMajor()

	switch given {
	case "patch":
		return &patch, nil
	case "minor":
		return &minor, nil
	case "major":
		return &major, nil
	}

	if version, err := parseVersion(given); err == nil {
		return version, nil
	}

	const custom = "custom"
	choice, err := c.Select(ctx, "What are we releasing?", []console.Item[string]{
		{Value: tagOf(&patch), Label: "Patch -> " + tagOf(&patch)},
		{Value: tagOf(&minor), Label: "Minor -> " + tagOf(&minor)},
		{Value: tagOf(&major), Label: "Major -> " + tagOf(&major)},
		{Value: custom, Label: "Custom"},
	}, console.Default(tagOf(&patch)))
	if err != nil {
		return nil, err
	}

	if choice == custom {
		choice, err = c.Ask(ctx, "Enter the version you want to release",
			console.Placeholder(tagOf(&patch)),
			console.Validate(func(answer string) error {
				if _, err := parseVersion(answer); err != nil {
					return errors.New("that isn't a version, such as " + tagOf(&patch))
				}

				return nil
			}),
		)
		if err != nil {
			return nil, err
		}
	}

	return parseVersion(choice)
}

func releaseVersion(ctx context.Context, c *console.Console, source []byte, tag string) error {
	c.Infof("Releasing version %s...", tag)

	if err := os.WriteFile(versionFile, versionConstant.ReplaceAll(source, []byte("${1}"+tag+"${3}")), 0o644); err != nil {
		return err
	}

	for _, arguments := range [][]string{
		{"add", versionFile},
		{"commit", "-m", "chore(release): bump version to " + tag},
		{"push"},
		{"tag", tag},
		{"tag", "latest", "-f"},
		{"push", "origin", tag},
		{"push", "origin", "latest", "-f"},
	} {
		c.Stepf("Executing `git %s`", strings.Join(arguments, " "))

		if err := runGit(ctx, arguments...); err != nil {
			c.Error(err.Error())
			c.Warn("Something went wrong. Double-check the working directory and maybe try again.")

			return console.Exit(1)
		}
	}

	c.Successf("Success! The new version %s has been tagged.", tag)
	c.Info("Now run scripts/build-release.sh, and publish a release with the archives in dist at https://github.com/koel/koel-go/releases.")

	return nil
}

func parseVersion(version string) (*semver.Version, error) {
	return semver.StrictNewVersion(strings.TrimPrefix(strings.TrimSpace(version), "v"))
}

func tagOf(version *semver.Version) string {
	return fmt.Sprintf("v%s", version)
}

func gitOutput(ctx context.Context, arguments ...string) (string, error) {
	result, err := process.EnsureSuccessful().Run(ctx, "git", arguments...)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(result.Output), nil
}

func runGit(ctx context.Context, arguments ...string) error {
	_, err := process.EnsureSuccessful().Timeout(0).Run(ctx, "git", arguments...)

	return err
}
