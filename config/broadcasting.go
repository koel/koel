package config

import "go.laravel.com/config"

// SendsLiveEvents is false only when live updates are turned off. Koel sends them to browsers itself, so any other
// BROADCAST_CONNECTION, such as the pusher or reverb one of PHP Koel, comes down to the same thing.
func SendsLiveEvents(env *config.Env) bool {
	switch env.String("BROADCAST_CONNECTION", "") {
	case "log", "discard":
		return false
	default:
		return true
	}
}

// configureBroadcasting keeps the framework from asking for a Reverb server, which Koel doesn't use.
func configureBroadcasting(broadcasting *config.Broadcasting) {
	broadcasting.Connection = "discard"
}
