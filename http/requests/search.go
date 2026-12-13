package requests

type Search struct {
	Terms         string `json:"q"`
	FavoritesOnly bool   `json:"favorites_only"`
}

// Keywords is the terms to search for. Without any, the request is invalid, where a rule would make it a bad request.
func (search Search) Keywords() (string, error) {
	if search.Terms == "" {
		return "", invalid("q", "The q field is required.")
	}

	return search.Terms, nil
}
