package enums

import "slices"

type SmartPlaylistModel string

const (
	SmartAlbumName    SmartPlaylistModel = "album.name"
	SmartArtistName   SmartPlaylistModel = "artist.name"
	SmartDateAdded    SmartPlaylistModel = "created_at"
	SmartDateModified SmartPlaylistModel = "updated_at"
	SmartFavorite     SmartPlaylistModel = "favorite"
	SmartGenre        SmartPlaylistModel = "genre"
	SmartLastPlayed   SmartPlaylistModel = "interactions.last_played_at"
	SmartLength       SmartPlaylistModel = "length"
	SmartPlayCount    SmartPlaylistModel = "interactions.play_count"
	SmartPlaylist     SmartPlaylistModel = "playlist"
	SmartRating       SmartPlaylistModel = "rating"
	SmartTitle        SmartPlaylistModel = "title"
	SmartUserID       SmartPlaylistModel = "interactions.user_id"
	SmartYear         SmartPlaylistModel = "year"
)

var smartPlaylistModels = []SmartPlaylistModel{
	SmartAlbumName, SmartArtistName, SmartDateAdded, SmartDateModified, SmartFavorite, SmartGenre, SmartLastPlayed,
	SmartLength, SmartPlayCount, SmartPlaylist, SmartRating, SmartTitle, SmartUserID, SmartYear,
}

func (model SmartPlaylistModel) IsKnown() bool {
	return slices.Contains(smartPlaylistModels, model)
}

func (model SmartPlaylistModel) IsNumeric() bool {
	return slices.Contains([]SmartPlaylistModel{SmartLength, SmartPlayCount, SmartRating, SmartYear}, model)
}

func (model SmartPlaylistModel) IsDate() bool {
	return slices.Contains([]SmartPlaylistModel{SmartLastPlayed, SmartDateAdded, SmartDateModified}, model)
}

func (model SmartPlaylistModel) IsText() bool {
	return slices.Contains([]SmartPlaylistModel{SmartAlbumName, SmartArtistName, SmartGenre, SmartTitle}, model)
}

// IsScopedToUser reports whether matching a song depends on the user's own ratings, favorites and playlists.
func (model SmartPlaylistModel) IsScopedToUser() bool {
	return slices.Contains([]SmartPlaylistModel{SmartFavorite, SmartPlaylist, SmartRating}, model)
}

func (model SmartPlaylistModel) SupportsOperator(operator SmartPlaylistOperator) bool {
	switch model {
	case SmartFavorite, SmartPlaylist:
		return operator == OperatorIs || operator == OperatorIsNot
	case SmartRating:
		return slices.Contains([]SmartPlaylistOperator{OperatorIs, OperatorIsNot, OperatorIsGreaterThan, OperatorIsLessThan, OperatorIsBetween}, operator)
	default:
		return true
	}
}

type SmartPlaylistOperator string

const (
	OperatorIs            SmartPlaylistOperator = "is"
	OperatorIsNot         SmartPlaylistOperator = "isNot"
	OperatorContains      SmartPlaylistOperator = "contains"
	OperatorNotContain    SmartPlaylistOperator = "notContain"
	OperatorIsBetween     SmartPlaylistOperator = "isBetween"
	OperatorIsGreaterThan SmartPlaylistOperator = "isGreaterThan"
	OperatorIsLessThan    SmartPlaylistOperator = "isLessThan"
	OperatorBeginsWith    SmartPlaylistOperator = "beginsWith"
	OperatorEndsWith      SmartPlaylistOperator = "endsWith"
	OperatorInLast        SmartPlaylistOperator = "inLast"
	OperatorNotInLast     SmartPlaylistOperator = "notInLast"
	OperatorIsNotBetween  SmartPlaylistOperator = "isNotBetween"
)

var smartPlaylistOperators = []SmartPlaylistOperator{
	OperatorIs, OperatorIsNot, OperatorContains, OperatorNotContain, OperatorIsBetween, OperatorIsGreaterThan,
	OperatorIsLessThan, OperatorBeginsWith, OperatorEndsWith, OperatorInLast, OperatorNotInLast, OperatorIsNotBetween,
}

func (operator SmartPlaylistOperator) IsKnown() bool {
	return slices.Contains(smartPlaylistOperators, operator)
}

func (operator SmartPlaylistOperator) IsPartialMatch() bool {
	return slices.Contains([]SmartPlaylistOperator{OperatorContains, OperatorNotContain, OperatorBeginsWith, OperatorEndsWith}, operator)
}

func (operator SmartPlaylistOperator) TakesTwoValues() bool {
	return operator == OperatorIsBetween || operator == OperatorIsNotBetween
}

func (operator SmartPlaylistOperator) TakesDayCount() bool {
	return operator == OperatorInLast || operator == OperatorNotInLast
}

func (operator SmartPlaylistOperator) IsNegative() bool {
	return operator == OperatorIsNot || operator == OperatorNotContain || operator == OperatorIsNotBetween
}

// Positive is the operator without its negation, which a "doesn't have" query on a relation carries instead.
func (operator SmartPlaylistOperator) Positive() SmartPlaylistOperator {
	switch operator {
	case OperatorIsNot:
		return OperatorIs
	case OperatorNotContain:
		return OperatorContains
	case OperatorIsNotBetween:
		return OperatorIsBetween
	default:
		return operator
	}
}

// SmartPlaylistLimitUnit is what a smart playlist's limit counts.
type SmartPlaylistLimitUnit string

const (
	LimitSongs   SmartPlaylistLimitUnit = "songs"
	LimitMinutes SmartPlaylistLimitUnit = "minutes"
	LimitHours   SmartPlaylistLimitUnit = "hours"
)

// SmartPlaylistOrder is the order a smart playlist picks and lists its songs in.
type SmartPlaylistOrder string

const (
	OrderRandom              SmartPlaylistOrder = "random"
	OrderMostPlayed          SmartPlaylistOrder = "most_played"
	OrderLeastPlayed         SmartPlaylistOrder = "least_played"
	OrderRecentlyAdded       SmartPlaylistOrder = "recently_added"
	OrderRecentlyPlayed      SmartPlaylistOrder = "recently_played"
	OrderLeastRecentlyPlayed SmartPlaylistOrder = "least_recently_played"
	OrderHighestRated        SmartPlaylistOrder = "highest_rated"
	OrderTitle               SmartPlaylistOrder = "title"
)

var SmartPlaylistOrders = []SmartPlaylistOrder{
	OrderRandom,
	OrderMostPlayed,
	OrderLeastPlayed,
	OrderRecentlyAdded,
	OrderRecentlyPlayed,
	OrderLeastRecentlyPlayed,
	OrderHighestRated,
	OrderTitle,
}
