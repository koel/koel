package console

import (
	"context"
	"flag"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services"
	"app/services/library"
	"app/services/scanning"
	"app/services/users"
)

const invalid = 2

type Scan struct {
	owner   ownerFlag
	private bool
	ignore  listFlag
	only    listFlag
	force   bool
	jobs    int
}

func (*Scan) Name() string        { return "koel:scan" }
func (*Scan) Aliases() []string   { return []string{"koel:sync"} }
func (*Scan) Description() string { return "Scan for songs in the configured directory" }

func (*Scan) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "record",
		Description: "A single watch record, such as \"CLOSE_WRITE,CLOSE /var/www/media/new.mp3\" from inotifywait",
	}}
}

func (scan *Scan) Flags(flags *flag.FlagSet) {
	scan.owner = ownerFlag{}
	scan.ignore = listFlag{}
	scan.only = listFlag{}

	addOwnerFlags(flags, &scan.owner, &scan.private)
	flags.Var(&scan.ignore, "ignore", "The comma-separated `tags` to ignore (exclude) from scanning")
	flags.Var(&scan.ignore, "I", "Shorthand for --ignore")
	flags.Var(&scan.only, "only", "The comma-separated `tags` to scan, ignoring all others")
	flags.BoolVar(&scan.force, "force", false, "Force re-scanning even unchanged files")
	flags.BoolVar(&scan.force, "F", false, "Shorthand for --force")
	flags.IntVar(&scan.jobs, "jobs", 0, "Number of files to scan at once")
	flags.IntVar(&scan.jobs, "J", 0, "Shorthand for --jobs")
}

func (scan *Scan) Run(ctx context.Context, c *console.Console) error {
	koel := services.From(ctx).Koel
	if koel.StorageDriver != enums.LocalStorage {
		c.Error("This command only works with the local storage driver.")

		return console.Exit(invalid)
	}

	mediaPath, err := library.MediaPath(ctx)
	if err != nil {
		return err
	}

	if mediaPath == "" && c.Input == nil {
		c.Error("Media path hasn't been configured. Run this command interactively to set it up.")

		return console.Exit(invalid)
	}

	ignores, err := library.ResolveIgnoredTags(scan.ignore, scan.only)
	if err != nil {
		c.Error(err.Error())

		return console.Exit(invalid)
	}

	if mediaPath == "" {
		if mediaPath, err = askForMediaPath(ctx, c); err != nil {
			return err
		}
	}

	owner, err := resolveOwner(ctx, c, scan.owner.id)
	if err != nil {
		return err
	}

	config := library.ScanConfiguration{
		Owner:                   owner,
		MakesPublic:             !scan.private,
		ExtractsFolderStructure: true,
		Force:                   scan.force,
		Ignores:                 ignores,
	}

	if len(c.Args) > 0 {
		return scanning.ScanWatchRecord(ctx, scanning.ParseWatchRecord(c.Args[0]), config)
	}

	jobs := scan.jobs
	if jobs <= 0 {
		jobs = koel.ScanJobs
	}

	return scanLibrary(ctx, c, mediaPath, config, max(jobs, 1))
}

func scanLibrary(ctx context.Context, c *console.Console, mediaPath string, config library.ScanConfiguration, jobs int) error {
	if jobs > 1 {
		c.Infof("Scanning %s with %d parallel workers.", mediaPath, jobs)
	} else {
		c.Infof("Scanning %s", mediaPath)
	}

	if len(config.Ignores) > 0 {
		names := make([]string, len(config.Ignores))
		for i, tag := range config.Ignores {
			names[i] = string(tag)
		}

		c.Infof("Ignoring tag(s): %s", strings.Join(names, ", "))
	}

	files, err := scanning.GatherFiles(ctx, mediaPath)
	if err != nil {
		return err
	}

	var summary scanning.ScanSummary
	if c.Verbosity >= console.Verbose {
		summary, err = scanning.Scan(ctx, files, config, jobs, func(result scanning.ScanResult) {
			c.Markup(describeResult(result, mediaPath))
		})
	} else {
		progress := c.Progress(len(files.Paths), "Scanning")
		summary, err = scanning.Scan(ctx, files, config, jobs, func(scanning.ScanResult) { progress.Advance(1) })
		if err != nil {
			progress.Fail("Scanning failed.")
		} else {
			progress.Finish("Scanning completed!")
		}
	}

	if err != nil {
		return err
	}

	c.NewLine()
	c.Markup(fmt.Sprintf("  • <fg=green>%d</> new or updated song(s)", summary.SuccessCount))
	c.Markup(fmt.Sprintf("  • <fg=yellow>%d</> unchanged song(s)", summary.SkippedCount))
	c.Markup(fmt.Sprintf("  • <fg=red>%d</> invalid file(s)", summary.ErrorCount))

	return nil
}

func describeResult(result scanning.ScanResult, mediaPath string) string {
	relativePath := strings.Trim(strings.TrimPrefix(result.Path, mediaPath), string(filepath.Separator))
	status := map[enums.ScanResultType]string{
		enums.ScanSuccess: "<fg=green>OK</>",
		enums.ScanSkipped: "<fg=yellow>SKIPPED</>",
		enums.ScanError:   "<fg=red>ERROR</>",
	}[result.Type]

	line := console.Escape(relativePath) + " " + status
	if result.Error != "" {
		line += "\n<fg=red>" + console.Escape(result.Error) + "</>"
	}

	return line
}

func askForMediaPath(ctx context.Context, c *console.Console) (string, error) {
	c.Warn("Media path hasn't been configured. Let's set it up.")

	path, err := c.Ask(ctx, "Absolute path to your media directory", console.Required(), console.Validate(checkMediaPath))
	if err != nil {
		return "", err
	}

	return library.UpdateMediaPath(ctx, path)
}

func checkMediaPath(path string) error {
	if !library.IsReadableDirectory(path) {
		return unreadableMediaPath{}
	}

	return nil
}

type unreadableMediaPath struct{}

func (unreadableMediaPath) Error() string {
	return "The path does not exist or is not readable. Try again."
}

func resolveOwner(ctx context.Context, c *console.Console, ownerID *int64) (models.User, error) {
	if ownerID == nil {
		admin, err := users.GetOrCreateFirstAdmin(ctx)
		if err != nil {
			return models.User{}, err
		}

		c.Warnf("No song owner specified. Setting the first admin (%s, ID %d) as owner.", admin.Name, admin.ID)

		return admin, nil
	}

	user, err := repositories.FindUser(ctx, *ownerID)
	if err != nil {
		return models.User{}, err
	}

	if user == nil {
		c.Errorf("User with ID %d does not exist.", *ownerID)

		return models.User{}, console.Exit(invalid)
	}

	c.Infof("Setting owner to %s (ID %d).", user.Name, user.ID)

	return *user, nil
}

func addOwnerFlags(flags *flag.FlagSet, owner *ownerFlag, private *bool) {
	usage := "The `ID` of the user who should own the newly scanned songs. Defaults to the first admin user."
	flags.Var(owner, "owner", usage)
	flags.Var(owner, "O", "Shorthand for --owner")
	flags.BoolVar(private, "private", false, "Whether to make the newly scanned songs private to the user")
	flags.BoolVar(private, "P", false, "Shorthand for --private")
}

type ownerFlag struct {
	id *int64
}

func (owner *ownerFlag) String() string {
	if owner == nil || owner.id == nil {
		return ""
	}

	return strconv.FormatInt(*owner.id, 10)
}

func (owner *ownerFlag) Set(value string) error {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return err
	}

	owner.id = &id

	return nil
}

type listFlag []string

func (list *listFlag) String() string {
	if list == nil {
		return ""
	}

	return strings.Join(*list, ",")
}

func (list *listFlag) Set(value string) error {
	*list = append(*list, value)

	return nil
}
