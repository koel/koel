package factories

import (
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/factory"

	"app/enums"
	"app/models"
	"app/values"
)

const day = 24 * time.Hour

var Setting = factory.New(func(fake *factory.Faker) models.Setting {
	return models.Setting{Key: fake.Unique().Slug(), Value: values.Lenient[jsontext.Value]{V: jsontext.Value(`"` + fake.Word() + `"`)}}
})

var Passkey = factory.New(func(fake *factory.Faker) models.Passkey {
	passkey := models.Passkey{Name: fake.Words(2), CredentialID: fake.Alphanumeric(32)}
	passkey.Credential.V.AAGUID = "00000000-0000-0000-0000-000000000000"

	return passkey
}).For("user", User)

var PersonalAccessToken = factory.New(func(fake *factory.Faker) models.PersonalAccessToken {
	return models.PersonalAccessToken{Name: "Koel", Token: fake.Alphanumeric(64)}
}).For("tokenable", User)

var BroadcastEvent = factory.New(func(fake *factory.Faker) models.BroadcastEvent {
	return models.BroadcastEvent{Name: fake.Word(), Payload: "{}", CreatedAt: fake.Now()}
})

var AgentConversation = factory.New(func(fake *factory.Faker) models.AgentConversation {
	return models.AgentConversation{ID: fake.UUID(), Title: fake.Sentence()}
}).For("user", User)

var AgentConversationMessage = factory.New(func(fake *factory.Faker) models.AgentConversationMessage {
	return models.AgentConversationMessage{
		ID:          fake.UUID(),
		Agent:       "koel",
		Role:        "user",
		Content:     fake.Sentence(),
		Attachments: "[]",
		ToolCalls:   "[]",
		ToolResults: "[]",
		Usage:       "[]",
		Meta:        "[]",
	}
}).For("conversation", AgentConversation)

var Embed = factory.New(func(fake *factory.Faker) models.Embed {
	return models.Embed{ID: lowerULID(fake), EmbeddableType: enums.EmbedPlayable}
}).For("user", User)

var Theme = factory.New(func(fake *factory.Faker) models.Theme {
	theme := models.Theme{ID: lowerULID(fake), Name: fake.Words(2)}
	theme.Properties.V.FontSize = 13

	return theme
}).For("user", User)

var RadioStation = factory.New(func(fake *factory.Faker) models.RadioStation {
	return models.RadioStation{ID: lowerULID(fake), Name: fake.Words(2), URL: fake.URL() + "/stream"}
}).For("user", User)

var ListeningSession = factory.New(func(fake *factory.Faker) models.ListeningSession {
	return models.ListeningSession{AnchoredAtMs: fake.Now().UnixMilli(), ActiveAt: fake.Now()}
}).For("host", User)

var ListeningSessionSong = factory.New(func(fake *factory.Faker) models.ListeningSessionSong {
	return models.ListeningSessionSong{SongID: fake.UUID(), Position: int64(fake.Number(0, 100))}
}).For("listening_session", ListeningSession)

var License = factory.New(func(fake *factory.Faker) models.License {
	return models.License{
		Key:  fake.UUID(),
		Hash: new(fake.Alphanumeric(64)),
		Instance: &values.Lenient[values.LicenseInstance]{V: values.LicenseInstance{
			ID:        fake.UUID(),
			Name:      "Koel Plus",
			CreatedAt: "2026-01-01 00:00:00",
		}},
		Meta: &values.Lenient[values.LicenseMeta]{V: values.LicenseMeta{
			CustomerID:    fake.UUID(),
			CustomerName:  fake.Name(),
			CustomerEmail: fake.Email(),
		}},
	}
})
