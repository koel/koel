package requests

import (
	"context"
	"encoding/json/v2"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/playlists"
	"app/support"
	"app/values"
)

const longestFolderName = 191

// AuthorizedPlaylist is the playlist in the path, when the ability allows the user to have it.
func AuthorizedPlaylist(r *web.Request, ability func(*models.Playlist) auth.Ability[models.User]) (models.Playlist, error) {
	playlist, err := repositories.GetPlaylistForUser(r, *r.User[models.User](), r.PathValue("playlist"))
	if err != nil {
		return playlist, err
	}

	return playlist, auth.Authorize(r, ability(&playlist))
}

type SmartPlaylistLimit struct {
	Value int64                        `json:"value"`
	Unit  enums.SmartPlaylistLimitUnit `json:"unit"`
}

func (limit *SmartPlaylistLimit) Rules() validation.Rules {
	return validation.For(limit,
		rule.Field(&limit.Value, rule.Required, rule.Min(1), rule.Max(100_000)),
		rule.Field(&limit.Unit, rule.Required, rule.In(enums.LimitSongs, enums.LimitMinutes, enums.LimitHours)),
	)
}

func (limit *SmartPlaylistLimit) value() *values.SmartPlaylistLimit {
	if limit == nil {
		return nil
	}

	return &values.SmartPlaylistLimit{Value: limit.Value, Unit: limit.Unit}
}

var knownSmartPlaylistOrder = rule.In(enums.SmartPlaylistOrders...)

// smartPlaylistRules accepts an empty list, which makes a standard playlist.
var smartPlaylistRules = rule.Func(func(_ context.Context, field validation.Field) error {
	if _, ok := field.Value.([]any); !ok {
		return field.Fail("The rules field must be an array.")
	}

	if _, ok := parseRuleGroups(field.Value); !ok {
		return field.Fail("Invalid smart playlist rules")
	}

	return nil
})

func parseRuleGroups(rules any) ([]values.SmartPlaylistRuleGroup, bool) {
	if rules == nil {
		return nil, true
	}

	encoded, err := json.Marshal(rules)
	if err != nil {
		return nil, false
	}

	return values.ParseSmartPlaylistRuleGroups(encoded)
}

func hasRules(rules any) bool {
	groups, _ := rules.([]any)

	return len(groups) > 0
}

type StorePlaylist struct {
	Name        string                    `json:"name"`
	Songs       []string                  `json:"songs"`
	Description *string                   `json:"description"`
	RuleGroups  any                       `json:"rules"`
	Limit       *SmartPlaylistLimit       `json:"limit"`
	Order       *enums.SmartPlaylistOrder `json:"order"`
	FolderID    *string                   `json:"folder_id"`
	FolderName  *string                   `json:"folder_name"`
	Cover       *string                   `json:"cover"`
}

func (input *StorePlaylist) Rules(r *web.Request) (validation.Rules, error) {
	viewer, err := viewerOf(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.Songs,
			rule.When(hasRules(input.RuleGroups), rule.Prohibited.Message("A playlist cannot have both songs and rules")),
			songsAccessibleTo(viewer),
		),
		rule.Field(&input.RuleGroups, smartPlaylistRules),
		rule.Field(&input.Order, knownSmartPlaylistOrder),
		rule.Field(&input.FolderID, rule.Bail, prohibitedAlongside(input.FolderName, "folder name"), playlistFolderOwnedBy(&viewer.User)),
		rule.Field(&input.FolderName, rule.Bail, prohibitedAlongside(input.FolderID, "folder id"), rule.Max(longestFolderName)),
		rule.Field(&input.Cover, imageData),
	), nil
}

func (input *StorePlaylist) Details() playlists.Details {
	groups, _ := parseRuleGroups(input.RuleGroups)

	return playlists.Details{
		Name:        input.Name,
		Description: support.ValueOf(input.Description),
		RuleGroups:  groups,
		FolderID:    input.FolderID,
		FolderName:  input.FolderName,
		Cover:       validation.Sometimes[*string]{Value: input.Cover, Present: input.Cover != nil},
	}
}

func (input *StorePlaylist) Selection() playlists.Selection {
	return playlists.Selection{Limit: input.Limit.value(), Order: input.Order}
}

type UpdatePlaylist struct {
	Name        string                                          `json:"name"`
	Description *string                                         `json:"description"`
	RuleGroups  any                                             `json:"rules"`
	Limit       validation.Sometimes[*SmartPlaylistLimit]       `json:"limit"`
	Order       validation.Sometimes[*enums.SmartPlaylistOrder] `json:"order"`
	FolderID    *string                                         `json:"folder_id"`
	FolderName  *string                                         `json:"folder_name"`
	Cover       validation.Sometimes[*string]                   `json:"cover"`
}

func (input *UpdatePlaylist) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required),
		rule.Field(&input.RuleGroups, smartPlaylistRules),
		rule.Field(&input.Order, knownSmartPlaylistOrder),
		rule.Field(&input.FolderID, rule.Bail, prohibitedAlongside(input.FolderName, "folder name"), playlistFolderOwnedBy(r.User[models.User]())),
		rule.Field(&input.FolderName, rule.Bail, prohibitedAlongside(input.FolderID, "folder id"), rule.Max(longestFolderName)),
		rule.Field(&input.Cover, imageData),
	), nil
}

func (input *UpdatePlaylist) Details() playlists.Details {
	groups, _ := parseRuleGroups(input.RuleGroups)

	return playlists.Details{
		Name:        input.Name,
		Description: support.ValueOf(input.Description),
		RuleGroups:  groups,
		FolderID:    input.FolderID,
		FolderName:  input.FolderName,
		Cover:       input.Cover,
	}
}

// Selection is nil when the request sends neither a limit nor an order.
func (input *UpdatePlaylist) Selection() *playlists.Selection {
	if !input.Limit.Present && !input.Order.Present {
		return nil
	}

	return &playlists.Selection{Limit: input.Limit.Value.value(), Order: input.Order.Value}
}

type AddPlaylistSongs struct {
	Songs []string `json:"songs"`
}

func (input *AddPlaylistSongs) Rules(r *web.Request) (validation.Rules, error) {
	viewer, err := viewerOf(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(input, rule.Field(&input.Songs, rule.Required, songsAccessibleTo(viewer))), nil
}

type MovePlaylistSongs struct {
	Songs     []string        `json:"songs"`
	Target    string          `json:"target"`
	Placement enums.Placement `json:"placement"`
}

func (input *MovePlaylistSongs) Rules() validation.Rules {
	return validation.For(input,
		rule.Field(&input.Songs, rule.Required, songsExist),
		rule.Field(&input.Target, rule.Required, rule.Exists("playlist_song", "song_id")),
		rule.Field(&input.Placement, rule.Required, rule.In(enums.PlaceBefore, enums.PlaceAfter)),
	)
}

type StorePlaylistFolder struct {
	Name     string  `json:"name"`
	ParentID *string `json:"parent_id"`
}

func (input *StorePlaylistFolder) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required, rule.Max(longestFolderName)),
		rule.Field(&input.ParentID, rule.Bail, rule.UUID, playlistFolderOwnedBy(r.User[models.User]())),
	), nil
}

type UpdatePlaylistFolder struct {
	Name     validation.Sometimes[string]  `json:"name"`
	ParentID validation.Sometimes[*string] `json:"parent_id"`
}

func (input *UpdatePlaylistFolder) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(input,
		rule.Field(&input.Name, rule.Required, rule.Max(longestFolderName)),
		rule.Field(&input.ParentID, rule.Bail, rule.UUID, playlistFolderOwnedBy(r.User[models.User]())),
	), nil
}

type FolderPlaylists struct {
	Playlists []string `json:"playlists"`
}

func (input *FolderPlaylists) Rules(r *web.Request) (validation.Rules, error) {
	viewer, err := viewerOf(r)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(input, rule.Field(&input.Playlists, rule.Required, playlistsAccessibleTo(viewer))), nil
}

type AcceptPlaylistInvite struct {
	Token string `json:"token"`
}

type RemovePlaylistCollaborator struct {
	Collaborator string `json:"collaborator"`
}

func (input *RemovePlaylistCollaborator) Rules() validation.Rules {
	input.Collaborator = strings.ToLower(input.Collaborator)

	return validation.For(input, rule.Field(&input.Collaborator, rule.Required, rule.Exists("users", "public_id")))
}
