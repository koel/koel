package library

import (
	"slices"
	"strings"

	"app/enums"
	"app/models"
)

// InvalidScanTagsError says what is wrong with --ignore or --only, in words the console shows as they are.
type InvalidScanTagsError struct {
	Message string
}

func (e InvalidScanTagsError) Error() string {
	return e.Message
}

var (
	ErrBothIgnoredAndOnly = InvalidScanTagsError{"Use either --ignore or --only, not both."}
	ErrNoTagsInOnly       = InvalidScanTagsError{"Give at least one tag to --only."}
)

// ScanConfiguration is who owns the songs a scan adds, whether they are public, and which tags the scan leaves as
// the songs have them.
type ScanConfiguration struct {
	Owner                   models.User
	MakesPublic             bool
	ExtractsFolderStructure bool
	Force                   bool
	Ignores                 []enums.ScanTag
}

func (config ScanConfiguration) IgnoresTag(tag enums.ScanTag) bool {
	return slices.Contains(config.Ignores, tag)
}

// ResolveIgnoredTags reads --ignore and --only. --only names the tags to keep, so every other tag is ignored.
func ResolveIgnoredTags(ignoreOptions, onlyOptions []string) ([]enums.ScanTag, error) {
	ignoredNames := parseTagNames(ignoreOptions)
	if len(onlyOptions) == 0 {
		return parseTags(ignoredNames, enums.AllScanTags)
	}

	onlyNames := parseTagNames(onlyOptions)
	if len(onlyNames) == 0 {
		return nil, ErrNoTagsInOnly
	}

	if len(ignoredNames) > 0 {
		return nil, ErrBothIgnoredAndOnly
	}

	onlyTags, err := parseTags(onlyNames, enums.UserScanTags)
	if err != nil {
		return nil, err
	}

	var ignored []enums.ScanTag
	for _, tag := range enums.UserScanTags {
		if !slices.Contains(onlyTags, tag) {
			ignored = append(ignored, tag)
		}
	}
	slices.Sort(ignored)

	return ignored, nil
}

func parseTagNames(options []string) []string {
	var names []string
	for _, option := range options {
		for name := range strings.SplitSeq(option, ",") {
			if name = strings.TrimSpace(name); name != "" {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)

	return slices.Compact(names)
}

func parseTags(names []string, allowed []enums.ScanTag) ([]enums.ScanTag, error) {
	var tags []enums.ScanTag
	var unknownNames []string

	for _, name := range names {
		if tag := enums.ScanTag(name); slices.Contains(allowed, tag) {
			tags = append(tags, tag)
		} else {
			unknownNames = append(unknownNames, name)
		}
	}

	if len(unknownNames) > 0 {
		return nil, InvalidScanTagsError{"Unknown tag(s): " + strings.Join(unknownNames, ", ")}
	}

	return tags, nil
}

// ScanResult is what became of one file.
type ScanResult struct {
	Path  string
	Type  enums.ScanResultType
	Error string
}

func (result ScanResult) String() string {
	line := string(result.Type) + ": " + result.Path
	if result.Type == enums.ScanError && result.Error != "" {
		line += " - " + result.Error
	}

	return line
}

type ScanSummary struct {
	ScanID       string
	SuccessCount int
	SkippedCount int
	ErrorCount   int
}

func (summary ScanSummary) HasValidFiles() bool {
	return summary.SuccessCount+summary.SkippedCount > 0
}
