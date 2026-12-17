package values

// AudioSource is where a player or a download gets audio from: a file Koel sends, or a link it redirects to.
type AudioSource struct {
	Path        string
	RedirectURL string

	// FileName is the name to download the file under, when it isn't the file's own.
	FileName string

	// IsTranscode tells Koel's own M4A files from the songs' original ones.
	IsTranscode bool

	// IsTemporary files are for one response, and go once it's sent.
	IsTemporary bool
}

func FileSource(path string) AudioSource {
	return AudioSource{Path: path}
}

func TranscodeSource(path string) AudioSource {
	return AudioSource{Path: path, IsTranscode: true}
}

func RedirectSource(url string) AudioSource {
	return AudioSource{RedirectURL: url}
}

func (source AudioSource) IsRedirect() bool {
	return source.RedirectURL != ""
}
