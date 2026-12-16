package unit_test

import (
	"encoding/json/jsontext"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/policies"
	"app/tests"
	"app/values"
)

func allows(client *laraveltest.Client, user models.User, ability auth.Ability[models.User]) bool {
	return auth.AuthorizeFor(client.Context(), &user, ability) == nil
}

func TestManagingSongsTakesThePermissionInTheCommunityEditionAndOwnershipOnPlus(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.UserWithRole(enums.RoleAdmin))
	user := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	song := client.Create(factories.Song.State(factories.OwnedBy(user)))

	if !allows(client, admin, policies.EditSongs([]models.Song{song})) || allows(client, user, policies.EditSongs([]models.Song{song})) {
		t.Fatal("in the community edition, whoever manages songs edits them")
	}

	tests.Plus(client)

	if allows(client, admin, policies.EditSongs([]models.Song{song})) || !allows(client, user, policies.EditSongs([]models.Song{song})) {
		t.Fatal("on Koel Plus, only the owner edits a song")
	}
}

func TestOnPlusASongIsAccessibleToItsOwnerAndAsPublicToTheOrganization(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	colleague := client.Create(factories.User.State(factories.InOrganizationOf(owner)))
	stranger := client.Create(factories.User)
	private := client.Create(factories.Song.State(factories.OwnedBy(owner)))
	public := client.Create(factories.Song.State(factories.OwnedBy(owner), factories.PublicSong))

	for _, scenario := range []struct {
		name    string
		user    models.User
		song    models.Song
		allowed bool
	}{
		{"the owner of a private song", owner, private, true},
		{"a colleague and a private song", colleague, private, false},
		{"a colleague and a public song", colleague, public, true},
		{"a stranger and a public song", stranger, public, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if allows(client, scenario.user, policies.AccessSong(&scenario.song)) != scenario.allowed {
				t.Errorf("should be allowed: %v", scenario.allowed)
			}
		})
	}
}

func TestAnEpisodeIsAccessibleToSubscribersOfItsPodcast(t *testing.T) {
	client := tests.Plus(tests.New(t))
	podcast := client.Create(factories.Podcast)
	subscriber := client.Create(factories.User)
	client.Create(factories.PodcastSubscription.For(&subscriber, "user").For(&podcast, "podcast"))
	episode := client.Create(factories.Song, func(song *models.Song) { song.PodcastID = &podcast.ID })

	if !allows(client, subscriber, policies.AccessSong(&episode)) || allows(client, client.Create(factories.User), policies.AccessSong(&episode)) {
		t.Fatal("only subscribers play an episode")
	}
}

func TestAListenTogetherMemberStreamsTheSongsTheActiveSessionQueues(t *testing.T) {
	client := tests.Plus(tests.New(t))
	member := client.Create(factories.User)
	song := client.Create(factories.Song.State(factories.OwnedBy(client.Create(factories.User))))
	session := client.Create(factories.ListeningSession)
	client.Create(factories.ListeningSessionSong.For(&session, "listening_session"), func(queued *models.ListeningSessionSong) {
		queued.SongID = song.ID
	})

	if err := model.AttachTo(client.Context(), &session, "members", member.ID); err != nil {
		t.Fatal(err)
	}

	if allows(client, member, policies.AccessSong(&song)) || !allows(client, member, policies.StreamSong(&song)) {
		t.Fatal("a member streams the queued song without otherwise having access")
	}

	client.Travel(31 * time.Minute)

	if allows(client, member, policies.StreamSong(&song)) {
		t.Fatal("an idle session queues nothing")
	}
}

func TestOnPlusAUserWhoHidesPublicMediaDoesNotAccessOthersAlbumsUnlessAGuest(t *testing.T) {
	client := tests.Plus(tests.New(t))
	owner := client.Create(factories.User)
	album := client.Create(factories.Album.For(&owner, "user"))
	client.Create(factories.Song.For(&album, "album").State(factories.OwnedBy(owner), factories.PublicSong))
	hidesPublicMedia := func(user *models.User) {
		user.OrganizationID = owner.OrganizationID
		user.StoredPreferences = new(values.Lenient[map[string]jsontext.Value]{V: map[string]jsontext.Value{"include_public_media": jsontext.Value("false")}})
	}

	colleague := client.Create(factories.UserWithRole(enums.RoleUser), hidesPublicMedia)
	guest := client.Create(factories.UserWithRole(enums.RoleGuest), hidesPublicMedia)

	if allows(client, colleague, policies.AccessAlbum(&album)) || !allows(client, guest, policies.AccessAlbum(&album)) {
		t.Fatal("public albums show to those who include public media, and to guests")
	}
}

func TestOnPlusMergingArtistsNeedsTheUserToOwnTheAlbumsInvolved(t *testing.T) {
	client := tests.Plus(tests.New(t))
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	source := client.Create(factories.Artist.For(&user, "user"))
	target := client.Create(factories.Artist.For(&user, "user"))
	client.Create(factories.Album.For(&user, "user").For(&source, "artist"), func(album *models.Album) { album.StoredName = "Ride" })

	if !allows(client, user, policies.MergeArtists(&source, &target)) {
		t.Fatal("the owner of everything merges")
	}

	client.Create(factories.Album.For(&other, "user").For(&target, "artist"), func(album *models.Album) { album.StoredName = "RIDE" })

	if allows(client, user, policies.MergeArtists(&source, &target)) {
		t.Fatal("a namesake album of someone else's blocks the merge")
	}
}

func TestManagingUsersNeedsTheSameOrganizationAndARoleThatOutranks(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.UserWithRole(enums.RoleAdmin))
	manager := client.Create(factories.UserWithRole(enums.RoleManager).State(factories.InOrganizationOf(admin)))
	user := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	outsider := client.Create(factories.UserWithRole(enums.RoleUser))

	for _, scenario := range []struct {
		name          string
		actor, target models.User
		allowed       bool
	}{
		{"an admin and a user", admin, user, true},
		{"an admin and themselves", admin, admin, false},
		{"an admin and an outsider", admin, outsider, false},
		{"a manager and a user", manager, user, true},
		{"a manager and an admin", manager, admin, false},
		{"a user and a manager", user, manager, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			if allows(client, scenario.actor, policies.UpdateUser(&scenario.target)) != scenario.allowed {
				t.Errorf("should be allowed: %v", scenario.allowed)
			}
		})
	}
}

func TestUploadingTakesManagingSongsInTheCommunityEditionAndAnythingButGuestOnPlus(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.UserWithRole(enums.RoleUser))
	guest := client.Create(factories.UserWithRole(enums.RoleGuest))

	if allows(client, user, policies.Upload()) {
		t.Fatal("a user doesn't upload in the community edition")
	}

	tests.Plus(client)

	if !allows(client, user, policies.Upload()) || allows(client, guest, policies.Upload()) {
		t.Fatal("anyone but a guest uploads on Koel Plus")
	}
}

func TestARadioStationIsSharedAndManagedWithinTheOrganization(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.UserWithRole(enums.RoleAdmin))
	owner := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	colleague := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	outsider := client.Create(factories.UserWithRole(enums.RoleAdmin))
	public := client.Create(factories.RadioStation.For(&owner, "user"), func(station *models.RadioStation) { station.IsPublic = true })
	private := client.Create(factories.RadioStation.For(&owner, "user"))

	if !allows(client, colleague, policies.AccessRadioStation(&public)) || allows(client, colleague, policies.AccessRadioStation(&private)) ||
		allows(client, outsider, policies.AccessRadioStation(&public)) {
		t.Fatal("public stations show only to the owner's organization")
	}

	if !allows(client, admin, policies.EditRadioStation(&private)) || allows(client, outsider, policies.EditRadioStation(&private)) ||
		allows(client, colleague, policies.EditRadioStation(&public)) {
		t.Fatal("only those who manage radio stations in the organization edit others' stations")
	}
}
