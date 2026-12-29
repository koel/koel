package support

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/config"
)

func TestSetEnvVariablesKeepsOtherLines(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, ".env")
	if err := os.WriteFile(path, []byte("# Database\nDB_HOST=localhost\nAPP_NAME=Koel"), 0o600); err != nil {
		t.Fatal(err)
	}

	password := `a b#c"d'e\f$HOME`
	err := SetEnvVariables(path, []EnvVariable{{Name: "DB_HOST", Value: "db"}, {Name: "KOEL_TEST_PASSWORD", Value: password}})
	if err != nil {
		t.Fatal(err)
	}

	contents, _ := os.ReadFile(path)
	want := "# Database\nDB_HOST=db\nAPP_NAME=Koel\n" + `KOEL_TEST_PASSWORD="a b#c\"d'e\\f\$HOME"` + "\n"
	if string(contents) != want {
		t.Fatalf("unexpected file:\n%s", contents)
	}

	if read := config.ReadEnv(directory).String("KOEL_TEST_PASSWORD", ""); read != password {
		t.Fatalf("the password reads back as %s", read)
	}
}

func TestSetEnvVariablesWritesATrailingBackslash(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, ".env")
	password := `a\b$HOME\`
	if err := SetEnvVariables(path, []EnvVariable{{Name: "KOEL_TEST_PASSWORD", Value: password}}); err != nil {
		t.Fatal(err)
	}

	if read := config.ReadEnv(directory).String("KOEL_TEST_PASSWORD", ""); read != password {
		t.Fatalf("the password reads back as %s", read)
	}
}
