package support

import (
	"errors"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"github.com/joho/godotenv"
)

// EnvVariable is a line of a .env file.
type EnvVariable struct {
	Name  string
	Value string
}

// ReadEnvVariable is empty without the file or the variable.
func ReadEnvVariable(path, name string) (string, error) {
	variables, err := godotenv.Read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	return variables[name], err
}

// SetEnvVariables replaces the lines of these variables in the .env file, or adds them at the end, and leaves every
// other line alone. A missing file is created, for its owner only.
func SetEnvVariables(path string, variables []EnvVariable) error {
	contents, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	updated := string(contents)
	if updated != "" && !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}

	for _, variable := range variables {
		existing := regexp.MustCompile(`(?m)^[ \t]*(?:export[ \t]+)?` + regexp.QuoteMeta(variable.Name) + `[ \t]*=.*$`)
		line := variable.Name + "=" + quoteEnvValue(variable.Value)

		if existing.MatchString(updated) {
			updated = existing.ReplaceAllLiteralString(updated, line)
		} else {
			updated += line + "\n"
		}
	}

	return os.WriteFile(path, []byte(updated), 0o600)
}

func quoteEnvValue(value string) string {
	if !strings.ContainsAny(value, " #\"'=\\$`") {
		return value
	}

	if strings.HasSuffix(value, `\`) && !strings.ContainsAny(value, " \t#\"'`") {
		return strings.ReplaceAll(value, "$", `\$`)
	}

	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `$`, `\$`).Replace(value) + `"`
}
