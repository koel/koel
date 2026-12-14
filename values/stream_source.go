package values

// StreamSource is where a player gets audio from: a file Koel sends, or a link it redirects to.
type StreamSource struct {
	Path        string
	RedirectURL string

	// FileName is the name to download the file under, when it isn't the file's own.
	FileName string

	// IsTranscode tells Koel's own M4A files from the songs' original ones.
	IsTranscode bool

	// IsTemporary files are for one response, and go once it's sent.
	IsTemporary bool
}

func FileSource(path string) StreamSource {
	return StreamSource{Path: path}
}

func TranscodeSource(path string) StreamSource {
	return StreamSource{Path: path, IsTranscode: true}
}

func RedirectSource(url string) StreamSource {
	return StreamSource{RedirectURL: url}
}

func (source StreamSource) IsRedirect() bool {
	return source.RedirectURL != ""
}
