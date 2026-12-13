// Package console holds Koel's console commands.
package console

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Scan{},
	&Watch{},
	&CollectTags{},
	&ExtractFolders{},
	&CreateSongPreviews{},
}
