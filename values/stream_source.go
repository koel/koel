package values

// StreamSource is where a player gets audio from: a file Koel sends, or a link it redirects to.
type StreamSource struct {
	Path        string
	RedirectURL string
}

func FileSource(path string) StreamSource {
	return StreamSource{Path: path}
}

func RedirectSource(url string) StreamSource {
	return StreamSource{RedirectURL: url}
}

func (source StreamSource) IsRedirect() bool {
	return source.RedirectURL != ""
}
