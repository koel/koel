package config

import (
	"strings"

	"go.laravel.com/config"
)

const Algolia = "algolia"

// Search holds the settings of the search engines the framework doesn't ship.
type Search struct {
	IndexPath     string
	AlgoliaAppID  string
	AlgoliaSecret string
}

func SearchFromEnv(env *config.Env) Search {
	return Search{
		IndexPath:     env.String("SEARCH_INDEX_PATH", ""),
		AlgoliaAppID:  env.String("ALGOLIA_APP_ID", ""),
		AlgoliaSecret: env.String("ALGOLIA_SECRET", ""),
	}
}

func configureSearch(search *config.Search, env *config.Env) {
	if engine, ok := env.Lookup("SEARCH_ENGINE"); ok {
		if strings.EqualFold(engine, "tantivy") {
			search.Engine = "database"
		}

		return
	}

	switch env.String("SCOUT_DRIVER", "tntsearch") {
	case "meilisearch":
		search.Engine = "meilisearch"
	case Algolia:
		search.Engine = Algolia
	case "null":
		search.Engine = "discard"
	default:
		search.Engine = "database"
	}
}
