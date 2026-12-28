package unit_test

import (
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func creating[M any](model *factory.Factory[M]) func(*laraveltest.Client) {
	return func(client *laraveltest.Client) {
		client.Create(model)
	}
}

func TestEveryFactoryCreatesARecordByDefault(t *testing.T) {
	for name, create := range map[string]func(*laraveltest.Client){
		"Organization":               creating(factories.Organization),
		"User":                       creating(factories.User),
		"Artist":                     creating(factories.Artist),
		"Album":                      creating(factories.Album),
		"Song":                       creating(factories.Song),
		"Playlist":                   creating(factories.Playlist),
		"PlaylistFolder":             creating(factories.PlaylistFolder),
		"PlaylistEntry":              creating(factories.PlaylistEntry),
		"PlaylistCollaborationToken": creating(factories.PlaylistCollaborationToken),
		"PlaylistRadio":              creating(factories.PlaylistRadio),
		"Genre":                      creating(factories.Genre),
		"Tag":                        creating(factories.Tag),
		"Folder":                     creating(factories.Folder),
		"Transcode":                  creating(factories.Transcode),
		"DuplicateUpload":            creating(factories.DuplicateUpload),
		"ScannedFile":                creating(factories.ScannedFile),
		"Setting":                    creating(factories.Setting),
		"Passkey":                    creating(factories.Passkey),
		"PersonalAccessToken":        creating(factories.PersonalAccessToken),
		"BroadcastEvent":             creating(factories.BroadcastEvent),
		"AgentConversation":          creating(factories.AgentConversation),
		"AgentConversationMessage":   creating(factories.AgentConversationMessage),
		"Embed":                      creating(factories.Embed),
		"Theme":                      creating(factories.Theme),
		"RadioStation":               creating(factories.RadioStation),
		"ListeningSession":           creating(factories.ListeningSession),
		"ListeningSessionSong":       creating(factories.ListeningSessionSong),
		"License":                    creating(factories.License),
		"Interaction":                creating(factories.Interaction),
		"Favorite":                   creating(factories.Favorite),
		"Rating":                     creating(factories.Rating),
		"Play":                       creating(factories.Play),
		"HiddenSong":                 creating(factories.HiddenSong),
		"QueueState":                 creating(factories.QueueState),
		"Podcast":                    creating(factories.Podcast),
		"PodcastSubscription":        creating(factories.PodcastSubscription),
	} {
		t.Run(name, func(t *testing.T) {
			create(tests.New(t))
		})
	}
}
