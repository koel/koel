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
		user    models.User
		song    models.Song
		allowed bool
	}{
		{owner, private, true},
		{colleague, private, false},
		{colleague, public, true},
		{stranger, public, false},
	} {
		if allows(client, scenario.user, policies.AccessSong(&scenario.song)) != scenario.allowed {
			t.Errorf("user %d on song %s should be allowed: %v", scenario.user.ID, scenario.song.ID, scenario.allowed)
		}
	}
}

func TestAnEpisodeIsAccessibleToSubscribersOfItsPodcast(t *testing.T) {
	client := tests.Plus(tests.New(t))
	podcast := client.Create(factories.Podcast)
	subscriber := client.Create(factories.User)
	client.Create(factories.PodcastSubscription.For("user", &subscriber).For("podcast", &podcast))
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
	client.Create(factories.ListeningSessionSong.For("listening_session", &session), func(queued *models.ListeningSessionSong) {
		queued.SongID = song.ID
	})

	if err := model.Attach(client.Context(), &session, "members", member.ID); err != nil {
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
	album := client.Create(factories.Album.For("user", &owner))
	client.Create(factories.Song.For("album", &album).State(factories.OwnedBy(owner), factories.PublicSong))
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
	source := client.Create(factories.Artist.For("user", &user))
	target := client.Create(factories.Artist.For("user", &user))
	client.Create(factories.Album.For("user", &user).For("artist", &source), func(album *models.Album) { album.StoredName = "Ride" })

	if !allows(client, user, policies.MergeArtists(&source, &target)) {
		t.Fatal("the owner of everything merges")
	}

	client.Create(factories.Album.For("user", &other).For("artist", &target), func(album *models.Album) { album.StoredName = "RIDE" })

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
		actor, target models.User
		allowed       bool
	}{
		{admin, user, true},
		{admin, admin, false},
		{admin, outsider, false},
		{manager, user, true},
		{manager, admin, false},
		{user, manager, false},
	} {
		if allows(client, scenario.actor, policies.UpdateUser(&scenario.target)) != scenario.allowed {
			t.Errorf("user %d managing user %d should be allowed: %v", scenario.actor.ID, scenario.target.ID, scenario.allowed)
		}
	}
}

func TestARadioStationIsSharedAndManagedWithinTheOrganization(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.UserWithRole(enums.RoleAdmin))
	owner := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	colleague := client.Create(factories.UserWithRole(enums.RoleUser).State(factories.InOrganizationOf(admin)))
	outsider := client.Create(factories.UserWithRole(enums.RoleAdmin))
	public := client.Create(factories.RadioStation.For("user", &owner), func(station *models.RadioStation) { station.IsPublic = true })
	private := client.Create(factories.RadioStation.For("user", &owner))

	if !allows(client, colleague, policies.AccessRadioStation(&public)) || allows(client, colleague, policies.AccessRadioStation(&private)) ||
		allows(client, outsider, policies.AccessRadioStation(&public)) {
		t.Fatal("public stations show only to the owner's organization")
	}

	if !allows(client, admin, policies.EditRadioStation(&private)) || allows(client, outsider, policies.EditRadioStation(&private)) ||
		allows(client, colleague, policies.EditRadioStation(&public)) {
		t.Fatal("only those who manage radio stations in the organization edit others' stations")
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

func TestALicenseIsActivatedOnlyOutsidePlus(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.UserWithRole(enums.RoleAdmin))

	if !allows(client, admin, policies.ActivateLicense()) {
		t.Fatal("an admin activates a license")
	}

	if allows(tests.Plus(client), admin, policies.ActivateLicense()) {
		t.Fatal("Koel Plus needs no other license")
	}
}

func TestBrowsingSomeoneElsesUploadsFolderIsDeniedWithAReason(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	folder := models.Folder{Path: "__KOEL_UPLOADS_$999__"}

	err := auth.AuthorizeFor(client.Context(), &user, policies.BrowseFolder(&folder))
	if err == nil || err.Error() != "You do not have permission to browse this folder." {
		t.Fatalf("unexpected denial %v", err)
	}
}
