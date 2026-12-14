package assistant

import (
	_ "embed"
	"strings"
	"text/template"

	"app/config"
)

//go:embed instructions.md.tmpl
var instructionsText string

var instructionsTemplate = template.Must(template.New("instructions").Parse(instructionsText))

func instructionsFor(koel config.Koel, searchesWeb bool) (string, error) {
	favoriteables := "songs, albums, artists"
	if koel.UsesRadio {
		favoriteables += ", radio stations"
	}
	if koel.UsesPodcasts {
		favoriteables += ", podcasts"
	}

	var instructions strings.Builder
	err := instructionsTemplate.Execute(&instructions, struct {
		Favoriteables string
		UsesRadio     bool
		UsesPodcasts  bool
		SearchesWeb   bool
	}{favoriteables, koel.UsesRadio, koel.UsesPodcasts, searchesWeb})

	return instructions.String(), err
}
