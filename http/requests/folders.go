package requests

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/repositories"
)

type Folders struct {
	IDs []string `json:"folders"`
}

func (input *Folders) Rules() validation.Rules {
	return validation.For(input, rule.Field(&input.IDs).Invalid("The folders field must be an array."))
}

// BrowsableFolder is the folder that the query asks for. It's nil for the library's root, which an unknown ID means
// too.
func BrowsableFolder(r *web.Request) (*models.Folder, error) {
	id := r.URL.Query().Get("folder")
	if id == "" {
		return nil, nil
	}

	folder, err := repositories.FindFolder(r, id)
	if folder == nil || err != nil {
		return nil, err
	}

	return folder, auth.Authorize(r, policies.BrowseFolder(folder))
}
