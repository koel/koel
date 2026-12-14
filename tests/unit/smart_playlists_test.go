package unit_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/repositories"
	"app/services/viewers"
	"app/tests"
	"app/values"
)

const ruleID = "9e3c4b38-6b4b-4bb0-9a43-8d4a8b8d2a01"

var smartNow = time.Date(2026, 10, 9, 15, 0, 0, 0, time.UTC)

func daysBefore(days int) *time.Time { return new(smartNow.AddDate(0, 0, -days)) }

func ruleGroup(subject, operator, value string) string {
	return fmt.Sprintf(`{"id":%q,"rules":[{"id":%q,"model":%q,"operator":%q,"value":%s}]}`, ruleID, ruleID, subject, operator, value)
}

func smartSongs(t *testing.T, client *laraveltest.Client, user models.User, playlist models.Playlist) []string {
	t.Helper()

	viewer, err := viewers.Of(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	songs, err := repositories.GetSongsOfSmartPlaylist(client.Context(), viewer, playlist)
	if err != nil {
		t.Fatal(err)
	}

	titles := make([]string, len(songs))
	for i, song := range songs {
		titles[i] = song.Title()
	}

	return titles
}

func assertRuleMatches(t *testing.T, client *laraveltest.Client, user models.User, subject, operator, value string, want ...string) {
	t.Helper()

	titles := smartSongs(t, client, user, models.Playlist{StoredRules: new("[" + ruleGroup(subject, operator, value) + "]")})
	slices.Sort(titles)
	slices.Sort(want)

	if !slices.Equal(titles, want) {
		t.Errorf("%s %s %s matches %v, want %v", subject, operator, value, titles, want)
	}
}

func songTitled(client *laraveltest.Client, title string, states ...func(*models.Song)) models.Song {
	return client.Create(factories.Song, append(states, func(song *models.Song) { song.StoredTitle = title })...)
}

func TestTextRulesMatchRegardlessOfCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songTitled(client, "Foo Something")
	songTitled(client, "Foo Nothing")
	songTitled(client, "Bar 100%", func(song *models.Song) { song.AlbumName, song.ArtistName = new("Homogenic"), new("Björk") })

	for _, scenario := range []struct {
		subject, operator, value string
		want                     []string
	}{
		{"title", "is", `["foo something"]`, []string{"Foo Something"}},
		{"title", "isNot", `["Bar 100%"]`, []string{"Foo Something", "Foo Nothing"}},
		{"title", "contains", `["some"]`, []string{"Foo Something"}},
		{"title", "notContain", `["Foo"]`, []string{"Bar 100%"}},
		{"title", "beginsWith", `["foo"]`, []string{"Foo Something", "Foo Nothing"}},
		{"title", "endsWith", `["nothing"]`, []string{"Foo Nothing"}},
		{"album.name", "is", `["homogenic"]`, []string{"Bar 100%"}},
		{"artist.name", "is", `["BJÖRK"]`, []string{"Bar 100%"}},
		{"artist.name", "beginsWith", `["BJÖ"]`, []string{"Bar 100%"}},
	} {
		assertRuleMatches(t, client, user, scenario.subject, scenario.operator, scenario.value, scenario.want...)
	}
}

func TestNumberRulesCompareAndCountAMissingYearAsNoneOfThem(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for title, year := range map[string]*int64{"1978": new(int64(1978)), "1980": new(int64(1980)), "2022": new(int64(2022)), "none": nil} {
		songTitled(client, title, func(song *models.Song) { song.Year, song.Length = year, 100.5 })
	}
	client.Create(factories.Interaction.For("user", user).For("song", songTitled(client, "played", func(song *models.Song) { song.Length = 300 })), func(interaction *models.Interaction) {
		interaction.PlayCount = 1000
	})

	for _, scenario := range []struct {
		subject, operator, value string
		want                     []string
	}{
		{"year", "is", `["1980"]`, []string{"1980"}},
		{"year", "isGreaterThan", `[1980]`, []string{"2022"}},
		{"year", "isLessThan", `[1980]`, []string{"1978"}},
		{"year", "isBetween", `[1978, 1980]`, []string{"1978", "1980"}},
		{"year", "isNotBetween", `[1978, 1980]`, []string{"2022", "none", "played"}},
		{"year", "isNot", `[2022]`, []string{"1978", "1980", "none", "played"}},
		{"length", "isGreaterThan", `[199]`, []string{"played"}},
		{"length", "isLessThan", `["100.6"]`, []string{"1978", "1980", "2022", "none"}},
		{"interactions.play_count", "isGreaterThan", `[999]`, []string{"played"}},
	} {
		assertRuleMatches(t, client, user, scenario.subject, scenario.operator, scenario.value, scenario.want...)
	}

	assertRuleMatches(t, client, client.Create(factories.User), "interactions.play_count", "isGreaterThan", `[999]`)
}

func TestDateRulesCoverWholeDays(t *testing.T) {
	client := tests.New(t).TravelTo(smartNow)
	user := client.Create(factories.User)
	for title, age := range map[string]int{"today": 0, "two days ago": 2, "four days ago": 4} {
		song := songTitled(client, title, func(song *models.Song) { song.CreatedAt = daysBefore(age) })
		client.Create(factories.Interaction.For("user", user).For("song", song), func(interaction *models.Interaction) { interaction.LastPlayedAt = daysBefore(age) })
	}
	songTitled(client, "never played", func(song *models.Song) { song.CreatedAt = daysBefore(30) })

	for _, scenario := range []struct {
		subject, operator, value string
		want                     []string
	}{
		{"created_at", "inLast", `[3]`, []string{"today", "two days ago"}},
		{"created_at", "notInLast", `["3"]`, []string{"four days ago", "never played"}},
		{"created_at", "is", `["2026-10-07"]`, []string{"two days ago"}},
		{"created_at", "isNot", `["2026-10-07"]`, []string{"today", "four days ago", "never played"}},
		{"created_at", "isBetween", `["2026-10-05", "2026-10-07"]`, []string{"two days ago", "four days ago"}},
		{"interactions.last_played_at", "inLast", `[3]`, []string{"today", "two days ago"}},
		{"interactions.last_played_at", "notInLast", `[3]`, []string{"four days ago", "never played"}},
		{"interactions.last_played_at", "is", `["2026-10-09"]`, []string{"today"}},
	} {
		assertRuleMatches(t, client, user, scenario.subject, scenario.operator, scenario.value, scenario.want...)
	}
}

func TestRulesOnGenresRatingsAndFavoritesReadTheUsersOwn(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	three, five, unrated := songTitled(client, "three"), songTitled(client, "five"), songTitled(client, "unrated")
	for song, stars := range map[*models.Song]int64{&three: 3, &five: 5} {
		client.Create(factories.Rating.For("user", user).For("rateable", song), func(rating *models.Rating) { rating.Rating = stars })
	}
	client.Create(factories.Rating.For("user", other).For("rateable", unrated), func(rating *models.Rating) { rating.Rating = 5 })
	client.Create(factories.Favorite.For("user", user).For("favoriteable", three))
	client.Create(factories.Favorite.For("user", other).For("favoriteable", five))
	genre := client.Create(factories.Genre, func(genre *models.Genre) { genre.Name = "Post Rock" })
	if err := model.Attach(client.Context(), &five, "genres", genre); err != nil {
		t.Fatal(err)
	}

	for _, scenario := range []struct {
		subject, operator, value string
		want                     []string
	}{
		{"rating", "is", `[3]`, []string{"three"}},
		{"rating", "is", `[0]`, []string{"unrated"}},
		{"rating", "isNot", `[3]`, []string{"five", "unrated"}},
		{"rating", "isLessThan", `[4]`, []string{"three", "unrated"}},
		{"rating", "isBetween", `[3, 5]`, []string{"three", "five"}},
		{"favorite", "is", `[true]`, []string{"three"}},
		{"favorite", "isNot", `[true]`, []string{"five", "unrated"}},
		{"favorite", "is", `[false]`, []string{"five", "unrated"}},
		{"genre", "is", `["post rock"]`, []string{"five"}},
		{"genre", "isNot", `["Post Rock"]`, []string{"three", "unrated"}},
		{"genre", "notContain", `["rock"]`, []string{"three", "unrated"}},
	} {
		assertRuleMatches(t, client, user, scenario.subject, scenario.operator, scenario.value, scenario.want...)
	}
}

func TestPlaylistRulesReadOnlyPlaylistsTheUserHas(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)
	song := songTitled(client, "in", func(song *models.Song) { song.OwnerID = &user.ID })
	songTitled(client, "out", func(song *models.Song) { song.OwnerID = &user.ID })
	holding := func(members map[int64]db.Values) string {
		playlist := client.Create(factories.Playlist.AttachWith("users", members))
		client.Create(factories.PlaylistEntry.For("playlist", playlist).For("song", song).For("user", user))

		return fmt.Sprintf("[%q]", playlist.ID)
	}
	own := holding(map[int64]db.Values{user.ID: {"role": enums.PlaylistOwner}})
	someoneElses := holding(map[int64]db.Values{other.ID: {"role": enums.PlaylistOwner}})
	collaborated := holding(map[int64]db.Values{other.ID: {"role": enums.PlaylistOwner}, user.ID: {"role": enums.PlaylistCollaborator}})

	assertRuleMatches(t, client, user, "playlist", "is", own, "in")
	assertRuleMatches(t, client, user, "playlist", "isNot", own, "out")
	assertRuleMatches(t, client, user, "playlist", "is", someoneElses)
	assertRuleMatches(t, client, user, "playlist", "is", collaborated)

	tests.Plus(client)
	assertRuleMatches(t, client, user, "playlist", "is", collaborated, "in")
}

func TestAnyGroupOfRulesMatchesButNeverAnEpisode(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songTitled(client, "Foo")
	songTitled(client, "Bar")
	songTitled(client, "Other")
	podcast := client.Create(factories.Podcast)
	client.Create(factories.PodcastSubscription.For("user", user).For("podcast", podcast))
	songTitled(client, "Bar", func(song *models.Song) { song.PodcastID = &podcast.ID })
	rules := "[" + ruleGroup("title", "is", `["Foo"]`) + "," + ruleGroup("title", "is", `["Bar"]`) + "]"

	titles := smartSongs(t, client, user, models.Playlist{StoredRules: &rules, SmartOrder: new(enums.OrderTitle)})
	if !slices.Equal(titles, []string{"Bar", "Foo"}) {
		t.Errorf("the groups match %v", titles)
	}
}

func TestEveryRuleOfAGroupMustMatch(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	songTitled(client, "Foo")
	songTitled(client, "Foo of 2020", func(song *models.Song) { song.Year = new(int64(2020)) })
	songTitled(client, "Bar")
	rules := fmt.Sprintf(`[{"id":%q,"rules":[
		{"model":"year","operator":"isNot","value":[2020]},
		{"model":"title","operator":"beginsWith","value":["Foo"]}
	]}]`, ruleID)

	if titles := smartSongs(t, client, user, models.Playlist{StoredRules: &rules}); !slices.Equal(titles, []string{"Foo"}) {
		t.Errorf("the group matches %v", titles)
	}
}

func everySong(order enums.SmartPlaylistOrder) models.Playlist {
	return models.Playlist{StoredRules: new("[" + ruleGroup("length", "isGreaterThan", "[0]") + "]"), SmartOrder: &order}
}

func TestSongsComeInTheSmartPlaylistsOrder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	listened := func(title string, age int, plays int64, playedDaysAgo int, stars int64) {
		song := songTitled(client, title, func(song *models.Song) { song.CreatedAt = daysBefore(age) })
		client.Create(factories.Interaction.For("user", user).For("song", song), func(interaction *models.Interaction) {
			interaction.PlayCount, interaction.LastPlayedAt = plays, daysBefore(playedDaysAgo)
		})
		client.Create(factories.Rating.For("user", user).For("rateable", song), func(rating *models.Rating) { rating.Rating = stars })
	}
	listened("often", 3, 10, 2, 3)
	listened("sometimes", 2, 2, 1, 5)
	songTitled(client, "never", func(song *models.Song) { song.CreatedAt = daysBefore(1) })

	for order, want := range map[enums.SmartPlaylistOrder][]string{
		enums.OrderMostPlayed:          {"often", "sometimes", "never"},
		enums.OrderLeastPlayed:         {"never", "sometimes", "often"},
		enums.OrderRecentlyAdded:       {"never", "sometimes", "often"},
		enums.OrderRecentlyPlayed:      {"sometimes", "often", "never"},
		enums.OrderLeastRecentlyPlayed: {"never", "often", "sometimes"},
		enums.OrderHighestRated:        {"sometimes", "often", "never"},
		enums.OrderTitle:               {"never", "often", "sometimes"},
	} {
		if titles := smartSongs(t, client, user, everySong(order)); !slices.Equal(titles, want) {
			t.Errorf("in the order %s, the songs are %v, want %v", order, titles, want)
		}
	}
}

func TestALimitKeepsTheFirstSongsInTheOrder(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, title := range []string{"C", "A", "B"} {
		songTitled(client, title, func(song *models.Song) { song.Length = 1500 })
	}

	for _, limit := range []values.SmartPlaylistLimit{
		{Value: 2, Unit: enums.LimitSongs},
		{Value: 1, Unit: enums.LimitHours},
		{Value: 50, Unit: enums.LimitMinutes},
	} {
		playlist := everySong(enums.OrderTitle)
		playlist.SmartLimit, playlist.SmartLimitUnit = &limit.Value, &limit.Unit

		if titles := smartSongs(t, client, user, playlist); !slices.Equal(titles, []string{"A", "B"}) {
			t.Errorf("a limit of %d %s keeps %v", limit.Value, limit.Unit, titles)
		}
	}
}

func TestOnlyRulesWhoseValuesFitAreRead(t *testing.T) {
	for rule, want := range map[[3]string]bool{
		{"artist.name", "is", `["bar"]`}:               true,
		{"artist.name", "is", `["bar", "baz"]`}:        false,
		{"artist.name", "is", `[]`}:                    false,
		{"artist.name", "<script>", `["bar"]`}:         false,
		{"foo", "contains", `["bar"]`}:                 false,
		{"created_at", "inLast", `["last week"]`}:      false,
		{"created_at", "is", `["10/05/2026"]`}:         false,
		{"year", "isGreaterThan", `["abc"]`}:           false,
		{"year", "isGreaterThan", `["2000"]`}:          true,
		{"year", "isBetween", `[2000]`}:                false,
		{"rating", "is", `[6]`}:                        false,
		{"rating", "contains", `[3]`}:                  false,
		{"favorite", "is", `["yes"]`}:                  false,
		{"favorite", "isBetween", `[true, false]`}:     false,
		{"playlist", "is", `["Road Trip"]`}:            false,
		{"playlist", "isNot", `["` + ruleID + `"]`}:    true,
		{"interactions.play_count", "is", `["1.5e1"]`}: true,
	} {
		if _, ok := values.ParseSmartPlaylistRuleGroups([]byte("[" + ruleGroup(rule[0], rule[1], rule[2]) + "]")); ok != want {
			t.Errorf("%v is valid: %v, want %v", rule, ok, want)
		}
	}
}

func TestARulesOwnIDMustBeAUUIDUnlessItIsLeftOut(t *testing.T) {
	for id, want := range map[string]bool{`"` + ruleID + `"`: true, `""`: true, `null`: true, `"bad"`: false} {
		rules := fmt.Sprintf(`[{"id":%q,"rules":[{"id":%s,"model":"title","operator":"is","value":["a"]}]}]`, ruleID, id)
		if _, ok := values.ParseSmartPlaylistRuleGroups([]byte(rules)); ok != want {
			t.Errorf("a rule with the ID %s is valid: %v, want %v", id, ok, want)
		}
	}
}
